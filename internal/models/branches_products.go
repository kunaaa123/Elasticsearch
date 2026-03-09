package models

type BranchProduct struct {
	BranchID  int `gorm:"column:branch_id;primaryKey" json:"branch_id"`
	ProductID int `gorm:"column:product_id;primaryKey" json:"product_id"`
}

func (BranchProduct) TableName() string {
	return "branches_products"
}
