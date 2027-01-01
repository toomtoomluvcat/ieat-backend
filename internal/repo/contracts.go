package repo

import (
	"context"

	"ieat-backend/internal/entity"
)

type UserRepo interface {
	GetByID(ctx context.Context, id uint) (entity.Users, error)
	FindOrCreateByEmail(ctx context.Context, email string) (entity.Users, error)
}

type CategorieRepo interface {
	Store(ctx context.Context, r *entity.Category) error
}

type SalesRepo interface {
	GetDailySales(ctx context.Context, email string, days int) ([]entity.DailySales, error)
	GetTopMenus(ctx context.Context, email string, date string, limit int) ([]entity.TopMenu, error)
}
