package entity

import (
	"errors"

	"gorm.io/gorm"
)

var ErrorRestaurantNotFound = errors.New("restaurant not found")

type Restaurants struct {
	gorm.Model
	Name string
}
