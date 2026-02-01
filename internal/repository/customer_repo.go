package repository

import (
	"errors"
	"fintech-multifinance-api/internal/domain"

	"gorm.io/gorm"
)

type customerRepository struct {
	db *gorm.DB
}

func NewCustomerRepository(db *gorm.DB) domain.CustomerRepository {
	return &customerRepository{db: db}
}

func (r *customerRepository) Create(tx interface{}, customer *domain.Customer) error {
	db := r.getDB(tx)
	return db.Create(customer).Error
}

func (r *customerRepository) GetByNIK(nik string) (*domain.Customer, error) {
	var cust domain.Customer
	err := r.db.Where("nik = ?", nik).First(&cust).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("customer not found")
		}
		return nil, err
	}
	return &cust, nil
}

func (r *customerRepository) UpdateLimit(tx interface{}, nik string, tenor int, newLimit float64) error {
	db := r.getDB(tx)

	var column string
	switch tenor {
	case 1:
		column = "limit_1month"
	case 2:
		column = "limit_2month"
	case 3:
		column = "limit_3month"
	case 6:
		column = "limit_6month"
	default:
		return errors.New("invalid tenor")
	}

	return db.Model(&domain.Customer{}).Where("nik = ?", nik).Update(column, newLimit).Error
}

func (r *customerRepository) CheckAvailableLimit(nik string, tenor int) (float64, error) {
	cust, err := r.GetByNIK(nik)
	if err != nil {
		return 0, err
	}

	if tenor == 1 {
		return cust.Limit1Month, nil
	} else if tenor == 2 {
		return cust.Limit2Month, nil
	} else if tenor == 3 {
		return cust.Limit3Month, nil
	} else if tenor == 6 {
		return cust.Limit6Month, nil
	}

	return 0, errors.New("invalid tenor")
}

func (r *customerRepository) getDB(tx interface{}) *gorm.DB {
	if tx != nil {
		if gormTx, ok := tx.(*gorm.DB); ok {
			return gormTx
		}
	}
	return r.db
}
