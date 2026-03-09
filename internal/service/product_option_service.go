package service

import (
	"errors"

	"ESSTS/internal/events"
	"ESSTS/internal/repository"

	"gorm.io/gorm"
)

type ProductOptionService interface {
	UpdateProductOption(id int, normal *float64, tagthai *float64) error
	DeleteProductOption(id int) error
}

type productOptionService struct {
	db       *gorm.DB
	repo     repository.ProductOptionRepository
	producer events.EventProducer
}

func NewProductOptionService(db *gorm.DB, repo repository.ProductOptionRepository, producer events.EventProducer) ProductOptionService {
	return &productOptionService{db: db, repo: repo, producer: producer}
}

func (s *productOptionService) UpdateProductOption(id int, normal *float64, tagthai *float64) error {
	if normal == nil || tagthai == nil {
		return errors.New("missing prices")
	}
	tx := s.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	opt, err := s.repo.GetByID(tx, id)
	if err != nil {
		tx.Rollback()
		return err
	}
	if err := s.repo.UpdatePrices(tx, id, normal, tagthai); err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Commit().Error; err != nil {
		return err
	}
	return s.producer.PublishProductOptionUpdated(events.ProductOptionUpdatedEvent{
		ProductOptionID: id,
		ProductID:       opt.ProductID,
	})
}

func (s *productOptionService) DeleteProductOption(id int) error {
	tx := s.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	opt, err := s.repo.GetByID(tx, id)
	if err != nil {
		tx.Rollback()
		return err
	}
	pid := opt.ProductID
	if err := s.repo.Delete(tx, id); err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Commit().Error; err != nil {
		return err
	}
	return s.producer.PublishProductOptionDeleted(events.ProductOptionDeletedEvent{
		ProductOptionID: id,
		ProductID:       pid,
	})
}
