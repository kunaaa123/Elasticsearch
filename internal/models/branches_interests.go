package models

type BranchInterest struct {
	BranchID   int `gorm:"column:branch_id;primaryKey" json:"branch_id"`
	InterestID int `gorm:"column:interest_id;primaryKey" json:"interest_id"`
}

func (BranchInterest) TableName() string {
	return "branches_interests"
}
