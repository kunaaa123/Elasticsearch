package models

type BranchLocation struct {
	ID         int      `gorm:"column:id;primaryKey" json:"id"`
	BranchID   int      `gorm:"column:branch_id" json:"branch_id"`
	ProvinceID int      `gorm:"column:province_id" json:"province_id"`
	Name       *float64 `gorm:"column:name" json:"name"` // เป็น float ตาม dump
}

func (BranchLocation) TableName() string {
	return "branch_location"
}
