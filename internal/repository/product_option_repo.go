package repository

import (
	"ESSTS/internal/models"

	"gorm.io/gorm"
)

type ProductOptionRepository interface {
	UpdatePrices(tx *gorm.DB, id int, normal *float64, tagthai *float64) error
	Delete(tx *gorm.DB, id int) error
	GetByID(tx *gorm.DB, id int) (*models.ProductOption, error)
}

type productOptionRepository struct{}

func NewProductOptionRepository() ProductOptionRepository {
	return &productOptionRepository{}
}

func (r *productOptionRepository) GetByID(tx *gorm.DB, id int) (*models.ProductOption, error) {
	var obj models.ProductOption
	if err := tx.First(&obj, id).Error; err != nil {
		return nil, err
	}
	return &obj, nil
}

func (r *productOptionRepository) UpdatePrices(tx *gorm.DB, id int, normal *float64, tagthai *float64) error {
	return tx.Model(&models.ProductOption{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"normal_price_thb":  normal,
			"tagthai_price_thb": tagthai,
		}).Error
}

func (r *productOptionRepository) Delete(tx *gorm.DB, id int) error {
	return tx.Delete(&models.ProductOption{}, id).Error
}
