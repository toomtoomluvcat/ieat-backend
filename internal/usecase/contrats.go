package usecase

import (
	"context"

	"ieat-backend/internal/entity"
)

type User interface {
	GetUser(ctx context.Context, id int64) (entity.Users, error)
}
