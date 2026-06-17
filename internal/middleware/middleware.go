package middleware

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/reddykartik/user-age-api/internal/logger"
	"go.uber.org/zap"
	"time"
)

func Recover() fiber.Handler {
	return func(c fiber.Ctx) error {
		defer func() {
			if r := recover(); r != nil {
				logger.Log.Error(
					"panic recovered",
					zap.Any("panic", r),
					zap.String("path", c.Path()),
					zap.String("method", c.Method()),
					zap.String("request_id", GetRequestID(c)),
				)
				_ = c.Status(fiber.StatusInternalServerError).JSON(
					fiber.Map{"message": "internal server error"},
				)
			}
		}()
		return c.Next()
	}
}

func Logger() fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		logger.Log.Info(
			"request",
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.Int("status", c.Response().StatusCode()),
			zap.Duration("latency", time.Since(start)),
			zap.String("request_id", GetRequestID(c)),
			zap.String("ip", c.IP()),
		)
		return err
	}
}

func RequestID() fiber.Handler {
	return func(c fiber.Ctx) error {
		id := uuid.New().String()
		c.Set("X-Request-Id", id)
		c.Locals("request_id", id)
		return c.Next()
	}
}

func GetRequestID(c fiber.Ctx) string {
	id, ok := c.Locals("request_id").(string)
	if !ok {
		return ""
	}
	return id
}
