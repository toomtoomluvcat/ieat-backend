package entity

import "github.com/google/uuid"

type Menu struct {
	ID           uuid.UUID  `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	Name         string     `gorm:"column:name;size:150;not null"`
	Price        float64    `gorm:"column:price;type:decimal(8,2);not null"`
	CategoriesID *uuid.UUID `gorm:"column:categories_id;type:uuid"` // nullable: ON DELETE SET NULL
}

func (Menu) TableName() string { return "menu" }
