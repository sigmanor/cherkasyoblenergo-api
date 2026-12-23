package middleware

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	fiberrecover "github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLogger_DoesNotLogAPIKey(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	defer slog.SetDefault(prev)

	app := fiber.New()
	app.Use(Logger())
	app.Get("/", func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-API-Key", "super-secret-api-key-value")

	_, err := app.Test(req)
	require.NoError(t, err)

	out := buf.String()
	assert.Contains(t, out, "api_key_present=true")
	assert.NotContains(t, out, "super")
	assert.NotContains(t, out, "value")
}

func TestLogger_NoAPIKey(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	defer slog.SetDefault(prev)

	app := fiber.New()
	app.Use(Logger())
	app.Get("/", func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })

	_, err := app.Test(httptest.NewRequest("GET", "/", nil))
	require.NoError(t, err)

	assert.Contains(t, buf.String(), "api_key_present=false")
}

func TestLogger_LogsStatusSentToClient(t *testing.T) {
	app := fiber.New()
	app.Use(Logger())
	app.Use(fiberrecover.New())
	app.Get("/ok", func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })
	app.Get("/limited", func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusTooManyRequests) })
	app.Get("/error", func(c *fiber.Ctx) error { return errors.New("boom") })
	app.Get("/panic", func(c *fiber.Ctx) error { panic("boom") })

	tests := map[string]int{
		"/ok":      fiber.StatusOK,
		"/limited": fiber.StatusTooManyRequests,
		"/error":   fiber.StatusInternalServerError,
		"/panic":   fiber.StatusInternalServerError,
		"/missing": fiber.StatusNotFound,
	}

	for path, want := range tests {
		t.Run(path, func(t *testing.T) {
			var buf bytes.Buffer
			prev := slog.Default()
			slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
			defer slog.SetDefault(prev)

			resp, err := app.Test(httptest.NewRequest("GET", path, nil))
			require.NoError(t, err)

			assert.Equal(t, want, resp.StatusCode)
			assert.Contains(t, buf.String(), fmt.Sprintf("status=%d", want))
		})
	}
}
