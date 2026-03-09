package models

import (
	"time"

	"gorm.io/datatypes"
)

type Branch struct {
	ID        uint           `gorm:"primaryKey;column:id"`
	Name      datatypes.JSON `gorm:"column:name"`
	UpdatedAt time.Time      `gorm:"column:updated_at"`
}

func (Branch) TableName() string { return "branch" }
