package main

import (
	"bytes"
	"log/slog"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"cherkasyoblenergo-api/internal/config"
	"cherkasyoblenergo-api/internal/database"
	"cherkasyoblenergo-api/internal/middleware"
	"cherkasyoblenergo-api/internal/models"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const testAPIKey = "test-api-key-value"

func setupApp(t *testing.T, maxRequests int) (*fiber.App, *gorm.DB, *bytes.Buffer) {
	t.Helper()
	t.Setenv("FORCE_HTTPS", "false")

	db, err := database.ConnectDB(config.Config{
		DBName:   filepath.Join(t.TempDir(), "test.db"),
		LogLevel: "silent",
	})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&models.IPRateLimit{}))

	limiter := middleware.NewIPRateLimiter(db, maxRequests)
	logs := &bytes.Buffer{}
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(logs, nil)))
	t.Cleanup(func() {
		slog.SetDefault(prev)
		limiter.Stop()
		if sqlDB, err := db.DB(); err == nil {
			sqlDB.Close()
		}
	})

	app := fiber.New()
	registerMiddleware(app, testAPIKey, limiter)
	app.Get("/", func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })
	return app, db, logs
}

func requestStatus(t *testing.T, app *fiber.App, apiKey string) int {
	t.Helper()
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-API-Key", apiKey)
	resp, err := app.Test(req)
	require.NoError(t, err)
	return resp.StatusCode
}

func TestMiddleware_InvalidKeyIsLoggedAndSkipsRateLimiter(t *testing.T) {
	app, db, logs := setupApp(t, 1)

	for i := 0; i < 3; i++ {
		assert.Equal(t, fiber.StatusUnauthorized, requestStatus(t, app, "wrong-key"))
	}

	var rows int64
	require.NoError(t, db.Model(&models.IPRateLimit{}).Count(&rows).Error)
	assert.Zero(t, rows, "requests without a valid key must not write to the database")
	assert.Equal(t, 3, bytes.Count(logs.Bytes(), []byte("status=401")))
}

func TestMiddleware_RateLimitedRequestIsLogged(t *testing.T) {
	app, _, logs := setupApp(t, 2)

	// Five requests exceed a limit of two even if a new minute starts in between.
	limited := 0
	for i := 0; i < 5; i++ {
		if requestStatus(t, app, testAPIKey) == fiber.StatusTooManyRequests {
			limited++
		}
	}

	assert.Positive(t, limited)
	assert.Equal(t, limited, bytes.Count(logs.Bytes(), []byte("status=429")))
}

func TestHealthCheckNeedsNoKeyAndIsNotLogged(t *testing.T) {
	_, db, logs := setupApp(t, 1)
	limiter := middleware.NewIPRateLimiter(db, 1)
	defer limiter.Stop()
	app := fiber.New()
	registerHealthCheck(app, db)
	registerMiddleware(app, testAPIKey, limiter)

	health := func() int {
		resp, err := app.Test(httptest.NewRequest("GET", "/healthz", nil))
		require.NoError(t, err)
		return resp.StatusCode
	}
	for i := 0; i < 3; i++ { // more often than the rate limit allows
		assert.Equal(t, fiber.StatusOK, health())
	}
	assert.NotContains(t, logs.String(), "HTTP request")
	assert.Equal(t, fiber.StatusUnauthorized, requestStatus(t, app, ""), "other routes still need a key")

	sqlDB, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())
	assert.Equal(t, fiber.StatusServiceUnavailable, health())
}
