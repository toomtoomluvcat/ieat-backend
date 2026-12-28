package user

import (
	"context"
	"errors"
	"fmt"

	"ieat-backend/internal/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repo struct{ db *gorm.DB }

func New(db *gorm.DB) *Repo {
	return &Repo{db: db}
}

func (r *Repo) GetByID(ctx context.Context, id uuid.UUID) (entity.Users, error) {
	var u entity.Users
	err := r.db.WithContext(ctx).Where("id = ?", id).
		Take(&u).
		Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.Users{}, entity.ErrUserNotFound
	}

	if err != nil {
		return entity.Users{}, fmt.Errorf("user repo -GetByID: %w", err)
	}
	return u, nil
}
