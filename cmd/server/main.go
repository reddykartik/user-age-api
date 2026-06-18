package main

import (
	// "context"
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
	"os"
	"os/signal"
	"syscall"
	"time"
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
  app.Get("/slow", func(c fiber.Ctx) error {
    time.Sleep(5 * time.Second)
      return c.SendString("done")
  })
	go func() {
		appLogger.Log.Info("server started", zap.String("port", cfg.AppPort))
		if err := app.Listen(":" + cfg.AppPort); err != nil {
			appLogger.Log.Error("server stopped", zap.Error(err))
		}
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	appLogger.Log.Info("shutdown signal received")
  shutdownDone := make(chan error, 1)
	/* ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()
	done := make(chan struct{}) */
	go func() {
    shutdownDone <- app.Shutdown()
		/* defer close(done)
		if err := app.Shutdown(); err != nil {
			appLogger.Log.Error("fiber shutdown failed", zap.Error(err))
		}
		pool.Close()
		appLogger.Log.Info("database closed") */
	}()

	select {
  case err := <-shutdownDone:
    if err != nil {
      appLogger.Log.Error("shutdown failed", zap.Error(err))
    }
  case <-time.After(10*time.Second):
    appLogger.Log.Warn("shutdown timeout reached")
  } 
  pool.Close()
  appLogger.Log.Info("database closed")
  appLogger.Log.Info("graceful shutdown complete")
}

