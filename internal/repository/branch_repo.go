package repository

import (
	"ESSTS/internal/models"

	"gorm.io/gorm"
)

type BranchRepository interface {
	GetByID(tx *gorm.DB, id uint) (*models.Branch, error)
	Update(tx *gorm.DB, branch *models.Branch) error
	Delete(tx *gorm.DB, id uint) error
}

type branchRepository struct{}

func NewBranchRepository() BranchRepository {
	return &branchRepository{}
}

func (r *branchRepository) GetByID(tx *gorm.DB, id uint) (*models.Branch, error) {
	var b models.Branch
	if err := tx.First(&b, id).Error; err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *branchRepository) Update(tx *gorm.DB, branch *models.Branch) error {
	return tx.Save(branch).Error
}

func (r *branchRepository) Delete(tx *gorm.DB, id uint) error {
	return tx.Delete(&models.Branch{}, id).Error
}
