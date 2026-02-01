package repository

import (
	"fintech-multifinance-api/internal/domain"

	"gorm.io/gorm"
)

type txManager struct {
	db *gorm.DB
}

func NewTransactionManager(db *gorm.DB) domain.TransactionManager {
	return &txManager{db: db}
}

func (tm *txManager) WithTransaction(fn func(tx interface{}) error) error {
	return tm.db.Transaction(func(tx *gorm.DB) error {
		return fn(tx)
	})
}
