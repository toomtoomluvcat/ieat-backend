package repo

import (
	"context"

	"ieat-backend/internal/entity"
)

type UserRepo interface {
	GetByID(ctx context.Context, id int64) (entity.Users, error)
}
