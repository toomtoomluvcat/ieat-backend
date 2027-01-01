package entity

import (
	"errors"

	"gorm.io/gorm"
)

var ErrUserNotFound = errors.New("user not found")

type Users struct {
	gorm.Model
	Email        string
	RestaurantID *uint `gorm:"column:restaurant_id"` // nil = ยังไม่มีร้าน
}
