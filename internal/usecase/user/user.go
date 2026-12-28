package user

import (
	"context"

	"ieat-backend/internal/entity"
	"ieat-backend/internal/repo"

	"github.com/google/uuid"
)

type UseCase struct{ repo repo.UserRepo }

func New(r repo.UserRepo) *UseCase {
	return &UseCase{repo: r}
}

func (uc *UseCase) GetUser(ctx context.Context, id uuid.UUID) (entity.Users, error) {
	return uc.repo.GetByID(ctx, id)
}
