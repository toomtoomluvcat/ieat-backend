package entity

import "github.com/google/uuid"

type Choice struct {
	ID         uuid.UUID `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	Title      string    `gorm:"column:title;size:100;not null"`
	ExtraPrice float64   `gorm:"column:extra_price;type:decimal(8,2);not null;default:0"`
	OptionID   uuid.UUID `gorm:"column:option_id;type:uuid;not null"`
}

func (Choice) TableName() string { return "choices" }
