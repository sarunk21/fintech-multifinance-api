package usecase

import (
	"errors"
	"fintech-multifinance-api/internal/domain"
	"fmt"
	"time"
)

type customerUsecase struct {
	customerRepo domain.CustomerRepository
	txRepo       domain.TransactionRepository
	txManager    domain.TransactionManager
}

func NewCustomerUsecase(
	customerRepo domain.CustomerRepository,
	txRepo domain.TransactionRepository,
	txManager domain.TransactionManager,
) domain.CustomerUsecase {
	return &customerUsecase{
		customerRepo: customerRepo,
		txRepo:       txRepo,
		txManager:    txManager,
	}
}

func (u *customerUsecase) RegisterCustomer(customer *domain.Customer) error {
	existing, _ := u.customerRepo.GetByNIK(customer.NIK)
	if existing != nil {
		return errors.New("customer with this NIK already exists")
	}

	customer.CreatedAt = time.Now()
	customer.UpdatedAt = time.Now()

	return u.customerRepo.Create(nil, customer)
}

func (u *customerUsecase) GetCustomerProfile(nik string) (*domain.Customer, error) {
	return u.customerRepo.GetByNIK(nik)
}

func (u *customerUsecase) CreateTransaction(req *domain.TransactionRequest) (*domain.Transaction, error) {
	limit, err := u.customerRepo.CheckAvailableLimit(req.CustomerNIK, req.TenorMonths)
	if err != nil {
		return nil, err
	}

	total := req.OTR + req.AdminFee
	if total > limit {
		return nil, fmt.Errorf("insufficient limit: available %.2f, required %.2f", limit, total)
	}

	rate := u.getInterestRate(req.TenorMonths)
	interest := req.OTR * rate
	installment := (req.OTR + interest + req.AdminFee) / float64(req.TenorMonths)

	tx := &domain.Transaction{
		CustomerNIK:       req.CustomerNIK,
		ContractNumber:    req.ContractNumber,
		OTR:               req.OTR,
		AdminFee:          req.AdminFee,
		InstallmentAmount: installment,
		InterestAmount:    interest,
		AssetName:         req.AssetName,
		TenorMonths:       req.TenorMonths,
		CreatedAt:         time.Now(),
	}

	err = u.txManager.WithTransaction(func(txn interface{}) error {
		err := u.txRepo.Create(txn, tx)
		if err != nil {
			return err
		}

		newLimit := limit - total
		err = u.customerRepo.UpdateLimit(txn, req.CustomerNIK, req.TenorMonths, newLimit)
		if err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return tx, nil
}

func (u *customerUsecase) getInterestRate(tenor int) float64 {
	rates := map[int]float64{
		1: 0.05,
		2: 0.08,
		3: 0.10,
		6: 0.15,
	}
	return rates[tenor]
}
