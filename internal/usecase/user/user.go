package user

import (
	"context"

	"ieat-backend/internal/entity"
	"ieat-backend/internal/repo"
)

type UseCase struct{ repo repo.UserRepo }

func New(r repo.UserRepo) *UseCase {
	return &UseCase{repo: r}
}

func (uc *UseCase) GetUser(ctx context.Context, id int64) (entity.Users, error) {
	return uc.repo.GetByID(ctx, id)
}
