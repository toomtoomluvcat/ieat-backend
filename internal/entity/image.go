package entity

import "gorm.io/gorm"

type Image struct {
	gorm.Model
	ImageURL string `gorm:"column:image_url;size:100;not null"`
	MenuID   uint   `gorm:"column:menu_id;not null"`
}

func (Image) TableName() string { return "images" }
