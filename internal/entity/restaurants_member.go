package entity

import "github.com/google/uuid"

type RestaurantsMember struct {
	ID            uuid.UUID `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	UsersID       uuid.UUID `gorm:"column:users_id;type:uuid;not null"`
	RestaurantsID uuid.UUID `gorm:"column:restaurants_id;type:uuid;not null"`
}

func (RestaurantsMember) TableName() string { return "restaurants_member" }
