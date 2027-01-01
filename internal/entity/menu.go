package entity

import "gorm.io/gorm"

type Menu struct {
	gorm.Model
	Name         string  `gorm:"column:name;size:150;not null"`
	Description  string  `gorm:"column:description;type:text;not null"`
	Price        float64 `gorm:"column:price;type:decimal(8,2);not null"`
	CategoriesID *uint   `gorm:"column:categories_id"` // nullable: ON DELETE SET NULL
}

func (Menu) TableName() string { return "menus" }
