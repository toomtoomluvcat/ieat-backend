package entity

import "gorm.io/gorm"

type Order struct {
	gorm.Model
	RestaurantID uint    `gorm:"column:restaurant_id;not null"`
	TableID      int16   `gorm:"column:table_id;type:smallint;not null"`
	Total        float64 `gorm:"column:total;type:decimal(10,2);not null"` // ราคารวม ณ เวลาที่สั่ง
}

func (Order) TableName() string { return "orders" }
