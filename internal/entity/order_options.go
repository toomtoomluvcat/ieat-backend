package entity

import "github.com/google/uuid"

type OrderOptions struct {
	ID          uuid.UUID `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	ChoiceID    uuid.UUID `gorm:"column:choice_id;type:uuid;not null"`
	OrderItemID uuid.UUID `gorm:"column:order_item_id;type:uuid;not null"`
}

func (OrderOptions) TableName() string { return "order_options" }
