package entity

import "github.com/google/uuid"

type Category struct {
	ID           uuid.UUID `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	Name         string    `gorm:"column:name;size:50;not null"`
	RestaurantID uuid.UUID `gorm:"column:restaurant_id;type:uuid;not null"`
}

func (Category) TableName() string { return "categories" }
