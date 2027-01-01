package entity

import (
	"errors"

	"gorm.io/gorm"
)

var (
	ErrorCategoryNameRequire = errors.New("category name is require")
	ErrorCategoryNameToolong = errors.New("category name must not exceed 100 characters")
)

type Category struct {
	gorm.Model
	Name         string `gorm:"column:name;size:50;not null"`
	RestaurantID uint   `gorm:"column:restaurant_id;not null"`
}

func (Category) TableName() string { return "categories" }
