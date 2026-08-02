package api

import (
	"context"
	"database/sql"
	"time"

	"github.com/gofiber/fiber/v2"
)

func NewHealth(app *fiber.App, db *sql.DB) {
	app.Get("/health", func(ctx *fiber.Ctx) error {
		return ctx.JSON(fiber.Map{"status": "ok"})
	})

	app.Get("/ready", func(ctx *fiber.Ctx) error {
		pingCtx, cancel := context.WithTimeout(ctx.Context(), 2*time.Second)
		defer cancel()
		if err := db.PingContext(pingCtx); err != nil {
			return ctx.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"status": "not_ready",
				"error":  "database unavailable",
			})
		}
		return ctx.JSON(fiber.Map{"status": "ready"})
	})
}
