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

type userController struct{ user usecase.Users }

type userResponse struct {
	ID    uint   `json:"id"`
	Email string `json:"email"`
}

// errorBody ใช้เฉพาะสร้างเอกสาร Swagger ตอบกลับ error
type errorBody struct {
	Error string `json:"error" example:"user not found"`
}

func NewUserRoutes(r fiber.Router, u usecase.Users) {
	c := &userController{user: u}
	r.Get("/users/:id", c.getByID)
}

// getByID godoc
// @Summary      Get a user by ID
// @Description  Returns the user with the given ID
// @Tags         users
// @Produce      json
// @Param        id   path      int     true  "User ID"
// @Success      200  {object}  userResponse
// @Failure      400  {object}  errorBody
// @Failure      404  {object}  errorBody
// @Failure      500  {object}  errorBody
// @Router       /api/v1/users/{id} [get]
func (uc *userController) getByID(c fiber.Ctx) error {
	parsed, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || parsed == 0 {
		return errorResponse(c, fiber.StatusBadRequest, "invalid user id")
	}

	ctx, cancel := context.WithTimeout(c.Context(), 3*time.Second)
	defer cancel()

	u, err := uc.user.GetUser(ctx, uint(parsed))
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
