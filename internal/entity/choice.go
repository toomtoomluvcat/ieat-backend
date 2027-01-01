package entity

import "gorm.io/gorm"

type Choice struct {
	gorm.Model
	Title      string  `gorm:"column:title;size:100;not null"`
	ExtraPrice float64 `gorm:"column:extra_price;type:decimal(8,2);not null;default:0"`
	OptionID   uint    `gorm:"column:option_id;not null"`
}

func (Choice) TableName() string { return "choices" }
