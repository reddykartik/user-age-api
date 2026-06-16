package main

import (
	"go.uber.org/zap"
	"github.com/gofiber/fiber/v3"
	"github.com/reddykartik/user-age-api/config"
  db "github.com/reddykartik/user-age-api/db/sqlc"
	"github.com/reddykartik/user-age-api/internal/routes"
	"github.com/reddykartik/user-age-api/internal/handler"
	"github.com/reddykartik/user-age-api/internal/services"
	"github.com/reddykartik/user-age-api/internal/repository"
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

	pool, err := config.ConnectDB(cfg)
	if err != nil {
		logger.Fatal(
			"database connection failed",
			zap.Error(err),
		)
	}

	defer pool.Close()

  queries := db.New(pool)
  repo := repository.New(queries)
  service := services.New(repo)
  user := handler.New(service)

	app := fiber.New()
	routes.Register(app, user)
	if err := app.Listen(":" + cfg.AppPort); err != nil {
		logger.Fatal(
			"server failed to start",
			zap.Error(err),
		)
	}
}
