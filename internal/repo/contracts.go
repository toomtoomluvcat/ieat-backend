package repo

import (
	"context"

	"ieat-backend/internal/entity"

	"github.com/google/uuid"
)

type UserRepo interface {
	GetByID(ctx context.Context, id uuid.UUID) (entity.Users, error)
}
