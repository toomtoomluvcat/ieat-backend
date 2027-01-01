package user

import (
	"context"
	"strings"

	"ieat-backend/internal/entity"
	"ieat-backend/internal/repo"
)

type UseCase struct{ repo repo.UserRepo }

func New(r repo.UserRepo) *UseCase {
	return &UseCase{repo: r}
}

func (uc *UseCase) GetUser(ctx context.Context, id uint) (entity.Users, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *UseCase) LoginByEmail(ctx context.Context, email string) (entity.Users, error) {
	return uc.repo.FindOrCreateByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
}
