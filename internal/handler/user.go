package handler

import (
	"github.com/gofiber/fiber/v3"
	"github.com/reddykartik/user-age-api/internal/models"
	"github.com/reddykartik/user-age-api/internal/services"
	"strconv"
)

type User struct {
	service *services.User
}

func New(service *services.User) *User {
	return &User{service}
}

func (h *User) Health(c fiber.Ctx) error {
	return Success(c, fiber.StatusOK, "Hello, World 👋!")
}

func (h *User) CreateUser(c fiber.Ctx) error {
	var req models.Request
	if err := c.Bind().Body(&req); err != nil {
		return Error(c, fiber.StatusBadRequest, err.Error())
	}
	user, err := h.service.CreateUser(c.Context(), req)
	if err != nil {
		return Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return Success(c, fiber.StatusCreated, user)
}

func (h *User) GetUser(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if id <= 0 {
		return Error(c, 400, "invalid user id")
	}
	if err != nil {
		return Error(c, fiber.StatusBadRequest, err.Error())
	}
	user, err := h.service.GetUser(c.Context(), int32(id))
	if err != nil {
		return Error(c, fiber.StatusNotFound, err.Error())
	}
	return Success(c, fiber.StatusOK, user)
}

func (h *User) UpdateUser(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if id <= 0 {
		return Error(c, 400, "invalid user id")
	}
	if err != nil {
		return Error(c, fiber.StatusBadRequest, err.Error())
	}
	var req models.Request
	if err := c.Bind().Body(&req); err != nil {
		return Error(c, fiber.StatusBadRequest, err.Error())

	}
	user, err := h.service.UpdateUser(c.Context(), int32(id), req)
	if err != nil {
		return Error(c, fiber.StatusInternalServerError, err.Error())

	}
	return Success(c, fiber.StatusOK, user)
}

func (h *User) DeleteUser(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if id <= 0 {
		return Error(c, 400, "invalid user id")
	}
	if err != nil {
		return Error(c, fiber.StatusBadRequest, err.Error())
	}
	err = h.service.DeleteUser(c.Context(), int32(id))
	if err != nil {
		return Error(c, fiber.StatusNotFound, err.Error())
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *User) ListUsers(c fiber.Ctx) error {
	page, err := strconv.Atoi(
		c.Query("page", "1"),
	)
	if err != nil || page < 1 {
		page = 1
	}
	limit, err := strconv.Atoi(
		c.Query("limit", "10"),
	)
	if err != nil || limit < 1 {
		limit = 10
	}

	users, err := h.service.ListUsers(
		c.Context(),
		page,
		limit,
	)
	if err != nil {
		return Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{
		"page":  page,
		"limit": limit,
		"data":  users,
	})
}
