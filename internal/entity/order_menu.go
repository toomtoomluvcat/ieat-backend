package entity

import "gorm.io/gorm"

type OrderMenu struct {
	gorm.Model
	OrderID uint `gorm:"column:order_id;not null"`
	MenuID  uint `gorm:"column:menu_id;not null"`
}

func (OrderMenu) TableName() string { return "order_menus" }
