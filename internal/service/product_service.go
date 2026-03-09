package service

import (
	"ESSTS/internal/events"
	"ESSTS/internal/models"
	"ESSTS/internal/repository"
	"encoding/json"
	"log"
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type ProductService struct {
	db       *gorm.DB
	repo     repository.ProductRepository
	producer events.EventProducer
}

func NewProductService(db *gorm.DB, repo repository.ProductRepository, producer events.EventProducer) *ProductService {
	return &ProductService{db: db, repo: repo, producer: producer}
}

// ---------------------
// UPDATE PRODUCT
// ---------------------
func (s *ProductService) UpdateProduct(id int, name map[string]string) error {
	txID := time.Now().UnixNano()
	log.Printf("[TX][product][%d] BEGIN txID=%d", id, txID)

	tx := s.db.Begin()
	if tx.Error != nil {
		log.Printf("[TX][product][%d] BEGIN ERROR: %v", id, tx.Error)
		return tx.Error
	}

	var exist models.Product
	if err := tx.First(&exist, id).Error; err != nil {
		log.Printf("[TX][product][%d] LOAD ERROR → ROLLBACK: %v", id, err)
		tx.Rollback()
		return err
	}
	log.Printf("[TX][product][%d] LOADED", id)

	raw, err := json.Marshal(name)
	if err != nil {
		log.Printf("[TX][product][%d] MARSHAL ERROR → ROLLBACK: %v", id, err)
		tx.Rollback()
		return err
	}

	if err := s.repo.UpdateProduct(tx, id, datatypes.JSON(raw)); err != nil {
		log.Printf("[TX][product][%d] UPDATE ERROR → ROLLBACK: %v", id, err)
		tx.Rollback()
		return err
	}
	log.Printf("[TX][product][%d] UPDATED", id)

	if err := tx.Commit().Error; err != nil {
		log.Printf("[TX][product][%d] COMMIT ERROR: %v", id, err)
		return err
	}
	log.Printf("[TX][product][%d] COMMIT OK → PUBLISH EVENT", id)

	return s.producer.PublishProductUpdated(events.ProductUpdatedEvent{ProductID: id})
}

// ---------------------
// DELETE PRODUCT
// ---------------------
func (s *ProductService) DeleteProduct(id int) error {
	txID := time.Now().UnixNano()
	log.Printf("[TX][product.delete][%d] BEGIN txID=%d", id, txID)

	tx := s.db.Begin()
	if tx.Error != nil {
		log.Printf("[TX][product.delete][%d] BEGIN ERROR: %v", id, tx.Error)
		return tx.Error
	}

	var exist models.Product
	if err := tx.First(&exist, id).Error; err != nil {
		log.Printf("[TX][product.delete][%d] LOAD ERROR → ROLLBACK: %v", id, err)
		tx.Rollback()
		return err
	}
	log.Printf("[TX][product.delete][%d] EXISTS", id)

	if err := s.repo.DeleteProduct(tx, id); err != nil {
		log.Printf("[TX][product.delete][%d] DELETE ERROR → ROLLBACK: %v", id, err)
		tx.Rollback()
		return err
	}
	log.Printf("[TX][product.delete][%d] DELETED", id)

	if err := tx.Commit().Error; err != nil {
		log.Printf("[TX][product.delete][%d] COMMIT ERROR: %v", id, err)
		return err
	}
	log.Printf("[TX][product.delete][%d] COMMIT OK → PUBLISH EVENT", id)

	return s.producer.PublishProductDeleted(events.ProductDeletedEvent{ProductID: id})
}
