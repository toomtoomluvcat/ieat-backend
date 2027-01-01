package user

import (
	"context"
	"errors"
	"fmt"

	"ieat-backend/internal/entity"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repo struct{ db *gorm.DB }

func New(db *gorm.DB) *Repo {
	return &Repo{db: db}
}

func (r *Repo) GetByID(ctx context.Context, id uint) (entity.Users, error) {
	var u entity.Users
	err := r.db.WithContext(ctx).Where("id = ?", id).
		Take(&u).
		Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.Users{}, entity.ErrUserNotFound
	}

	if err != nil {
		return entity.Users{}, fmt.Errorf("user repo - GetByID: %w", err)
	}
	return u, nil
}

func (r *Repo) FindOrCreateByEmail(ctx context.Context, email string) (entity.Users, error) {
	db := r.db.WithContext(ctx)

	// ON CONFLICT DO NOTHING: login พร้อมกันสองแท็บก็ไม่สร้าง user ซ้ำ
	err := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "email"}},
		DoNothing: true,
	}).Create(&entity.Users{Email: email}).Error
	if err != nil {
		return entity.Users{}, fmt.Errorf("user repo - FindOrCreateByEmail - create: %w", err)
	}

	var u entity.Users
	err = db.Where("email = ?", email).Take(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) { // มีอยู่แต่ถูก soft delete
		return entity.Users{}, entity.ErrUserNotFound
	}
	if err != nil {
		return entity.Users{}, fmt.Errorf("user repo - FindOrCreateByEmail - find: %w", err)
	}
	return u, nil
}
