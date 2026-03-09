package repository

import (
	"ESSTS/internal/models"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type InterestRepository interface {
	UpdateName(tx *gorm.DB, id int, name datatypes.JSON) error
	Delete(tx *gorm.DB, id int) error
	GetByID(tx *gorm.DB, id int) (*models.Interest, error)
}

type interestRepository struct{}

func NewInterestRepository() InterestRepository { return &interestRepository{} }

func (r *interestRepository) GetByID(tx *gorm.DB, id int) (*models.Interest, error) {
	var obj models.Interest
	if err := tx.First(&obj, id).Error; err != nil {
		return nil, err
	}
	return &obj, nil
}

func (r *interestRepository) UpdateName(tx *gorm.DB, id int, name datatypes.JSON) error {
	return tx.Model(&models.Interest{}).
		Where("id = ?", id).
		Update("name", name).Error
}

func (r *interestRepository) Delete(tx *gorm.DB, id int) error {
	return tx.Delete(&models.Interest{}, id).Error
}
