package entity

// TableName ทำให้ GORM map struct Restaurants ไปยังตาราง restaurants
func (Restaurants) TableName() string { return "restaurants" }
