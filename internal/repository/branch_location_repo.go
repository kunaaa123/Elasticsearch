package repository

import (
	"ESSTS/internal/models"

	"gorm.io/gorm"
)

type BranchLocationRepository interface {
	GetByID(tx *gorm.DB, id int) (*models.BranchLocation, error)
	UpdateName(tx *gorm.DB, id int, name string) error
	Delete(tx *gorm.DB, id int) error
}

type branchLocationRepository struct{}

func NewBranchLocationRepository() BranchLocationRepository { return &branchLocationRepository{} }

func (r *branchLocationRepository) GetByID(tx *gorm.DB, id int) (*models.BranchLocation, error) {
	var m models.BranchLocation
	if err := tx.First(&m, id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *branchLocationRepository) Create(tx *gorm.DB, bl *models.BranchLocation) error {
	return tx.Create(bl).Error
}

func (r *branchLocationRepository) UpdateName(tx *gorm.DB, id int, name string) error {
	return tx.Model(&models.BranchLocation{}).
		Where("id = ?", id).
		Update("name", name).
		Error
}

func (r *branchLocationRepository) Delete(tx *gorm.DB, id int) error {
	return tx.Delete(&models.BranchLocation{}, id).Error
}
