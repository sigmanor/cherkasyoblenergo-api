package middleware

import (
	"errors"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"
)

func Logger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		duration := time.Since(start)

		attrs := []any{
			slog.String("method", c.Method()),
			slog.String("path", c.Path()),
			slog.Int("status", responseStatus(c, err)),
			slog.Duration("duration", duration),
			slog.String("ip", c.IP()),
			// Never log the key itself, even partially.
			slog.Bool("api_key_present", c.Get("X-API-Key") != ""),
		}

		slog.Info("HTTP request", attrs...)

		return err
	}
}

// responseStatus returns the status the client will get. When a handler returns an error,
// Fiber writes the response only after all middleware has finished, so at this point
// c.Response() still holds the default 200.
func responseStatus(c *fiber.Ctx, err error) int {
	if err == nil {
		return c.Response().StatusCode()
	}
	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		return fiberErr.Code
	}
	return fiber.StatusInternalServerError
}
