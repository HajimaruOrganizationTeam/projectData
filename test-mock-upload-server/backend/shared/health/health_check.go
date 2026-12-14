package health

import (
	"context"

	"github.com/gofiber/fiber/v2"
)

type Checker interface {
	Ping(context.Context) error
}

type options struct {
	serviceName string
	checker     Checker
	database    Checker
}

type Option func(*options)

func WithServiceName(name string) Option {
	return func(o *options) { o.serviceName = name }
}

func WithR2(checker Checker) Option {
	return func(o *options) { o.checker = checker }
}

func WithDatabase(checker Checker) Option {
	return func(o *options) { o.database = checker }
}

func RegisterRoutes(app *fiber.App, opts ...Option) {
	cfg := options{serviceName: "r2-upload-backend"}
	for _, opt := range opts {
		opt(&cfg)
	}

	live := func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "no-store")
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": cfg.serviceName,
		})
	}
	ready := func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "no-store")
		if cfg.checker == nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"status": "unavailable",
				"checks": fiber.Map{"r2": "missing"},
			})
		}
		if err := cfg.checker.Ping(c.UserContext()); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"status": "unavailable",
				"checks": fiber.Map{"r2": "error"},
			})
		}
		return c.JSON(fiber.Map{
			"status": "ok",
			"checks": fiber.Map{"r2": "ok"},
		})
	}

	databaseHealth := func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "no-store")
		if cfg.database == nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"status":   "unavailable",
				"database": "missing",
			})
		}
		if err := cfg.database.Ping(c.UserContext()); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"status":   "unavailable",
				"database": "disconnected",
			})
		}
		return c.JSON(fiber.Map{
			"status":   "ok",
			"database": "connected",
		})
	}

	app.Get("/health", live)
	app.Get("/health/db", databaseHealth)
	app.Get("/ready", ready)
}
