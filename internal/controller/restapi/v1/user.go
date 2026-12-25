package v1

import (
	"context"
	"errors"
	"strconv"
	"time"

	"ieat-backend/internal/entity"
	"ieat-backend/internal/usecase"

	"github.com/gofiber/fiber/v3"
)

type userController struct{ user usecase.User }

type userResponse struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
}

func NewUserRoutes(r fiber.Router, u usecase.User) {
	c := &userController{user: u}
	r.Get("/users/:id", c.getByID)
}

func (uc *userController) getByID(c fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return errorResponse(c, fiber.StatusBadRequest, "invalid user id")
	}

	ctx, cancel := context.WithTimeout(c.Context(), 3*time.Second)
	defer cancel()

	u, err := uc.user.GetUser(ctx, id)
	if errors.Is(err, entity.ErrUserNotFound) {
		return errorResponse(c, fiber.StatusNotFound, "user not found")
	}

	if err != nil {
		return errorResponse(c, fiber.StatusInternalServerError, "internal server error")
	}

	return c.JSON(userResponse{ID: u.ID, Email: u.Email})
}

func errorResponse(c fiber.Ctx, status int, msg string) error {
	return c.Status(status).JSON(fiber.Map{"error": msg})
}
