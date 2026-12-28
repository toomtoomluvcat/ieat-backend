package entity

import "github.com/google/uuid"

type OrderMenu struct {
	ID      uuid.UUID `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	OrderID uuid.UUID `gorm:"column:order_id;type:uuid;not null"`
	MenuID  uuid.UUID `gorm:"column:menu_id;type:uuid;not null"`
}

func (OrderMenu) TableName() string { return "order_menu" }
