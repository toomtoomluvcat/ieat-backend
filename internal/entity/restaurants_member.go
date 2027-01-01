package entity

import "gorm.io/gorm"

type RestaurantsMember struct {
	gorm.Model
	UsersID       uint `gorm:"column:users_id;not null"`
	RestaurantsID uint `gorm:"column:restaurants_id;not null"`
}

func (RestaurantsMember) TableName() string { return "restaurants_member" }
