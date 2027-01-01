package entity

import "gorm.io/gorm"

type OrderOptions struct {
	gorm.Model
	ChoiceID    uint `gorm:"column:choice_id;not null"`
	OrderItemID uint `gorm:"column:order_item_id;not null"`
}

func (OrderOptions) TableName() string { return "order_options" }
