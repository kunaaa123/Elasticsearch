package service

import (
	"ESSTS/internal/events"
	"ESSTS/internal/repository"
	"encoding/json"
	"log"
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type BranchService interface {
	UpdateBranch(id uint, name map[string]string) error
	DeleteBranch(id uint) error
}

type branchService struct {
	db       *gorm.DB
	repo     repository.BranchRepository
	producer events.EventProducer
}

func NewBranchService(db *gorm.DB, repo repository.BranchRepository, producer events.EventProducer) BranchService {
	return &branchService{db: db, repo: repo, producer: producer}
}

func (s *branchService) UpdateBranch(id uint, name map[string]string) error {
	txID := time.Now().UnixNano()
	log.Printf("[TX][branch][%d] BEGIN txID=%d", id, txID)

	tx := s.db.Begin()
	if tx.Error != nil {
		log.Printf("[TX][branch][%d] BEGIN ERROR: %v", id, tx.Error)
		return tx.Error
	}

	branch, err := s.repo.GetByID(tx, id)
	if err != nil {
		log.Printf("[TX][branch][%d] LOAD ERROR → ROLLBACK: %v", id, err)
		tx.Rollback()
		return err
	}
	log.Printf("[TX][branch][%d] LOADED", id)

	raw, err := json.Marshal(name)
	if err != nil {
		log.Printf("[TX][branch][%d] MARSHAL ERROR → ROLLBACK: %v", id, err)
		tx.Rollback()
		return err
	}
	branch.Name = datatypes.JSON(raw)

	if err := s.repo.Update(tx, branch); err != nil {
		log.Printf("[TX][branch][%d] UPDATE ERROR → ROLLBACK: %v", id, err)
		tx.Rollback()
		return err
	}
	log.Printf("[TX][branch][%d] UPDATED", id)

	if err := tx.Commit().Error; err != nil {
		log.Printf("[TX][branch][%d] COMMIT ERROR: %v", id, err)
		return err
	}
	log.Printf("[TX][branch][%d] COMMIT OK → PUBLISH EVENT", id)

	return s.producer.PublishBranchUpdated(events.BranchUpdatedEvent{BranchID: id})
}

func (s *branchService) DeleteBranch(id uint) error {
	txID := time.Now().UnixNano()
	log.Printf("[TX][branch.delete][%d] BEGIN txID=%d", id, txID)

	tx := s.db.Begin()
	if tx.Error != nil {
		log.Printf("[TX][branch.delete][%d] BEGIN ERROR: %v", id, tx.Error)
		return tx.Error
	}

	if _, err := s.repo.GetByID(tx, id); err != nil {
		log.Printf("[TX][branch.delete][%d] LOAD ERROR → ROLLBACK: %v", id, err)
		tx.Rollback()
		return err
	}
	log.Printf("[TX][branch.delete][%d] EXISTS", id)

	if err := s.repo.Delete(tx, id); err != nil {
		log.Printf("[TX][branch.delete][%d] DELETE ERROR → ROLLBACK: %v", id, err)
		tx.Rollback()
		return err
	}
	log.Printf("[TX][branch.delete][%d] DELETED", id)

	if err := tx.Commit().Error; err != nil {
		log.Printf("[TX][branch.delete][%d] COMMIT ERROR: %v", id, err)
		return err
	}
	log.Printf("[TX][branch.delete][%d] COMMIT OK → PUBLISH EVENT", id)

	return s.producer.PublishBranchDeleted(events.BranchDeletedEvent{BranchID: id})
}
