package category

import (
	"context"
	"fmt"

	"ieat-backend/internal/entity"

	"gorm.io/gorm"
)

type categoryModel struct {
	ID           uint
	Name         string
	RestaurantID uint
}

type Repo struct{ db *gorm.DB }

func New(db *gorm.DB) *Repo {
	return &Repo{db: db}
}

func (r *Repo) Store(ctx context.Context, e *entity.Category) error {
	m := categoryModel{Name: e.Name}

	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return fmt.Errorf("category repo - Store: %w", err)
	}

	return nil
}
