package entity

import (
	"errors"

	"github.com/google/uuid"
)

var ErrorRestaurantNotFound = errors.New("restaurant not found")

type Restaurants struct{
	ID uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name string
}