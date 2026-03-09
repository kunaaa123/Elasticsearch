package service

import (
	"ESSTS/internal/events"
	"ESSTS/internal/repository"

	"encoding/json"
	"errors"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type InterestService interface {
	UpdateInterest(id int, name map[string]string) error
	DeleteInterest(id int) error
}

type interestService struct {
	db       *gorm.DB
	repo     repository.InterestRepository
	producer events.EventProducer
}

func NewInterestService(db *gorm.DB, repo repository.InterestRepository, producer events.EventProducer) InterestService {
	return &interestService{db: db, repo: repo, producer: producer}
}

func (s *interestService) UpdateInterest(id int, name map[string]string) error {
	if len(name) == 0 {
		return errors.New("empty name")
	}
	tx := s.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	obj, err := s.repo.GetByID(tx, id)
	if err != nil {
		tx.Rollback()
		return err
	}
	raw, _ := json.Marshal(name)
	if err := s.repo.UpdateName(tx, obj.ID, datatypes.JSON(raw)); err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Commit().Error; err != nil {
		return err
	}
	return s.producer.PublishInterestUpdated(events.InterestUpdatedEvent{InterestID: id})
}

func (s *interestService) DeleteInterest(id int) error {
	tx := s.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	_, err := s.repo.GetByID(tx, id)
	if err != nil {
		tx.Rollback()
		return err
	}
	if err := s.repo.Delete(tx, id); err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Commit().Error; err != nil {
		return err
	}
	return s.producer.PublishInterestDeleted(events.InterestDeletedEvent{InterestID: id})
}
