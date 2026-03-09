package repository

import (
	"ESSTS/internal/models"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type ProductRepository interface {
	UpdateProduct(tx *gorm.DB, id int, name datatypes.JSON) error
	DeleteProduct(tx *gorm.DB, id int) error
}

type productRepository struct{}

func NewProductRepository() ProductRepository { return &productRepository{} }

func (r *productRepository) UpdateProduct(tx *gorm.DB, id int, name datatypes.JSON) error {
	return tx.Model(&models.Product{}).
		Where("id = ?", id).
		Update("name", name).
		Error
}

func (r *productRepository) DeleteProduct(tx *gorm.DB, id int) error {
	return tx.Delete(&models.Product{}, id).Error
}
