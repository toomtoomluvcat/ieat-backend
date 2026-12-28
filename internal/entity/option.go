package entity

import "github.com/google/uuid"

type Option struct {
	ID            uuid.UUID `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	Title         string    `gorm:"column:title;size:100;not null"`
	IsMultiChoice bool      `gorm:"column:is_multi_choice;not null;default:false"`
	IsRequired    bool      `gorm:"column:is_required;not null;default:false"`
	MenuID        uuid.UUID `gorm:"column:menu_id;type:uuid;not null"`
}

func (Option) TableName() string { return "options" }
