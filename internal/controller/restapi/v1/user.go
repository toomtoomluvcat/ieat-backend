package v1

import (
	"context"
	"errors"
	"time"

	"ieat-backend/internal/entity"
	"ieat-backend/internal/usecase"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type userController struct{ user usecase.User }

type userResponse struct {
	ID    uuid.UUID `json:"id"`
	Email string    `json:"email"`
}

// errorBody ใช้เฉพาะสร้างเอกสาร Swagger ตอบกลับ error
type errorBody struct {
	Error string `json:"error" example:"user not found"`
}

func NewUserRoutes(r fiber.Router, u usecase.User) {
	c := &userController{user: u}
	r.Get("/users/:id", c.getByID)
}

// getByID godoc
// @Summary      ดึงข้อมูลผู้ใช้ตาม ID
// @Description  คืนข้อมูลผู้ใช้จาก UUID
// @Tags         users
// @Produce      json
// @Param        id   path      string  true  "User ID (UUID)"
// @Success      200  {object}  userResponse
// @Failure      400  {object}  errorBody
// @Failure      404  {object}  errorBody
// @Failure      500  {object}  errorBody
// @Router       /v1/users/{id} [get]
func (uc *userController) getByID(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil || id == uuid.Nil {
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
