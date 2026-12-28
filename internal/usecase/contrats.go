package usecase

import (
	"context"

	"ieat-backend/internal/entity"

	"github.com/google/uuid"
)

type User interface {
	GetUser(ctx context.Context, id uuid.UUID) (entity.Users, error)
}
