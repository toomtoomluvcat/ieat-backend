package sales

import (
	"context"

	"ieat-backend/internal/entity"
	"ieat-backend/internal/repo"
)

type UseCase struct{ repo repo.SalesRepo }

func New(r repo.SalesRepo) *UseCase { return &UseCase{repo: r} }

func (u *UseCase) GetDailySales(ctx context.Context, email string, days int) ([]entity.DailySales, error) {
	return u.repo.GetDailySales(ctx, email, days)
}

func (u *UseCase) GetTopMenus(ctx context.Context, email string, date string, limit int) ([]entity.TopMenu, error) {
	return u.repo.GetTopMenus(ctx, email, date, limit)
}
