package main

import (
	"github.com/gofiber/fiber/v3"
  "go.uber.org/zap"
	"github.com/reddykartik/user-age-api/config"
	appLogger "github.com/reddykartik/user-age-api/internal/logger"
)

func main() {
	logger := appLogger.New()
	defer logger.Sync()

	cfg, err := config.Load()
  if err != nil {
    logger.Fatal(
      "failed to load configuration",
      zap.Error(err),
    )
  }

	db, err := config.ConnectDB(cfg)
	if err != nil {
		logger.Fatal(
      "database connection failed",
      zap.Error(err),
    )
	}

	defer db.Close()

	app := fiber.New()
	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Hello, World 👋!")
	})
  if err := app.Listen(":" + cfg.AppPort); err != nil {
    logger.Fatal(
      "server failed to start",
      zap.Error(err),
    )
  }
}
