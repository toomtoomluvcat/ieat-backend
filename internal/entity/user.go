package entity

import "errors"

var ErrUserNotFound = errors.New("user not found")

type Users struct {
	ID    int64 `gorm:"primaryKey"`
	Email string
}
