package repository

import (
	"errors"
	"fintech-multifinance-api/internal/domain"

	"gorm.io/gorm"
)

type transactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) domain.TransactionRepository {
	return &transactionRepository{db: db}
}

func (r *transactionRepository) Create(tx interface{}, transaction *domain.Transaction) error {
	db := r.getDB(tx)
	return db.Create(transaction).Error
}

func (r *transactionRepository) GetByCustomerNIK(nik string) ([]domain.Transaction, error) {
	var transactions []domain.Transaction
	err := r.db.Where("customer_nik = ?", nik).Order("created_at DESC").Find(&transactions).Error
	return transactions, err
}

func (r *transactionRepository) GetByContractNumber(contractNumber string) (*domain.Transaction, error) {
	var transaction domain.Transaction
	err := r.db.Where("contract_number = ?", contractNumber).First(&transaction).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("transaction not found")
		}
		return nil, err
	}
	return &transaction, nil
}

func (r *transactionRepository) getDB(tx interface{}) *gorm.DB {
	if tx != nil {
		if gormTx, ok := tx.(*gorm.DB); ok {
			return gormTx
		}
	}
	return r.db
}
