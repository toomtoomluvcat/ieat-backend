package entity

import "gorm.io/gorm"

type Option struct {
	gorm.Model
	Title         string `gorm:"column:title;size:100;not null"`
	IsMultiChoice bool   `gorm:"column:is_multi_choice;not null;default:false"`
	IsRequire     bool   `gorm:"column:is_require;not null;default:false"`
	MenuID        uint   `gorm:"column:menu_id;not null"`
}

func (Option) TableName() string { return "options" }
