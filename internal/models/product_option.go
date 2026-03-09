package models

import "time"

type ProductOption struct {
	ID              int       `gorm:"primaryKey;column:id"`
	NormalPriceTHB  *float64  `gorm:"column:normal_price_thb"`
	TagthaiPriceTHB *float64  `gorm:"column:tagthai_price_thb"`
	ProductID       int       `gorm:"column:product_id"`
	UpdatedAt       time.Time `gorm:"column:updated_at"`
}

func (ProductOption) TableName() string { return "product_option" }
