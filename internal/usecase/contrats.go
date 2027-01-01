package usecase

import (
	"context"

	"ieat-backend/internal/entity"
)

type Users interface {
	GetUser(ctx context.Context, id uint) (entity.Users, error)
	// LoginByEmail หา user จาก email ถ้ายังไม่มีจะสร้างให้
	LoginByEmail(ctx context.Context, email string) (entity.Users, error)
}

type Sales interface {
	GetDailySales(ctx context.Context, email string, days int) ([]entity.DailySales, error)
	GetTopMenus(ctx context.Context, email string, date string, limit int) ([]entity.TopMenu, error)
}
