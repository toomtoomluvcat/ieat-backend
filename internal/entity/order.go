package entity

import "github.com/google/uuid"

type Order struct {
	ID           uuid.UUID `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	RestaurantID uuid.UUID `gorm:"column:restaurant_id;type:uuid;not null"`
	TableID      int16     `gorm:"column:table_id;type:smallint;not null"`
}

func (Order) TableName() string { return "orders" }
