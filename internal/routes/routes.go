package routes

import (
	"github.com/gofiber/fiber/v3"
	"github.com/reddykartik/user-age-api/internal/handler"
)

func Register(
	app *fiber.App,
	h *handler.User,
) {
	app.Get("/", h.Health)
	users := app.Group("/users")
	users.Post("/", h.CreateUser)
	users.Get("/", h.ListUsers)
	users.Get("/:id", h.GetUser)
	users.Put("/:id", h.UpdateUser)
	users.Delete("/:id", h.DeleteUser)
}
