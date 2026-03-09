package models

import (
	"time"

	"gorm.io/datatypes"
)

type Interest struct {
	ID        int            `gorm:"primaryKey;column:id"`
	Name      datatypes.JSON `gorm:"column:name"`
	UpdatedAt time.Time      `gorm:"column:updated_at"`
}

func (Interest) TableName() string { return "interest" }
