package entity

import "github.com/google/uuid"

type Image struct {
	ID       uuid.UUID `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	ImageURL string    `gorm:"column:image_url;size:100;not null"`
	OrderID  uuid.UUID `gorm:"column:order_id;type:uuid;not null"`
}

func (Image) TableName() string { return "images" }
