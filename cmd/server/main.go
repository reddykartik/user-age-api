package main

import (
	"github.com/gofiber/fiber/v3"
	"github.com/reddykartik/user-age-api/config"
	db "github.com/reddykartik/user-age-api/db/sqlc"
	"github.com/reddykartik/user-age-api/internal/handler"
	appLogger "github.com/reddykartik/user-age-api/internal/logger"
	"github.com/reddykartik/user-age-api/internal/middleware"
	"github.com/reddykartik/user-age-api/internal/repository"
	"github.com/reddykartik/user-age-api/internal/routes"
	"github.com/reddykartik/user-age-api/internal/services"
	"go.uber.org/zap"
)

func main() {
	appLogger.Init()
	defer appLogger.Sync()
	cfg, err := config.Load()
	if err != nil {
		appLogger.Log.Fatal(
			"failed to load configuration",
			zap.Error(err),
		)
	}

	pool, err := config.ConnectDB(cfg)
	if err != nil {
		appLogger.Log.Fatal(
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
	app.Use(middleware.Recover())
	app.Use(middleware.RequestID())
	app.Use(middleware.Logger())
	routes.Register(app, user)
	/* app.Get("/panic", func(c fiber.Ctx) error {
		panic("test panic")
	}) */
	if err := app.Listen(":" + cfg.AppPort); err != nil {
		appLogger.Log.Fatal(
			"server failed to start",
			zap.Error(err),
		)
	}
}
