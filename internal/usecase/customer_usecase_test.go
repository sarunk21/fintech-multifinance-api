package usecase

import (
	"errors"
	"fintech-multifinance-api/internal/domain"
	"testing"
	"time"
)

type mockCustomerRepo struct {
	customers map[string]*domain.Customer
}

func (m *mockCustomerRepo) Create(tx interface{}, customer *domain.Customer) error {
	if _, exists := m.customers[customer.NIK]; exists {
		return errors.New("customer already exists")
	}
	m.customers[customer.NIK] = customer
	return nil
}

func (m *mockCustomerRepo) GetByNIK(nik string) (*domain.Customer, error) {
	customer, exists := m.customers[nik]
	if !exists {
		return nil, errors.New("customer not found")
	}
	return customer, nil
}

func (m *mockCustomerRepo) UpdateLimit(tx interface{}, nik string, tenor int, newLimit float64) error {
	customer, exists := m.customers[nik]
	if !exists {
		return errors.New("customer not found")
	}
	switch tenor {
	case 1:
		customer.Limit1Month = newLimit
	case 2:
		customer.Limit2Month = newLimit
	case 3:
		customer.Limit3Month = newLimit
	case 6:
		customer.Limit6Month = newLimit
	}
	return nil
}

func (m *mockCustomerRepo) CheckAvailableLimit(nik string, tenor int) (float64, error) {
	customer, exists := m.customers[nik]
	if !exists {
		return 0, errors.New("customer not found")
	}
	switch tenor {
	case 1:
		return customer.Limit1Month, nil
	case 2:
		return customer.Limit2Month, nil
	case 3:
		return customer.Limit3Month, nil
	case 6:
		return customer.Limit6Month, nil
	}
	return 0, errors.New("invalid tenor")
}

type mockTransactionRepo struct {
	transactions []domain.Transaction
}

func (m *mockTransactionRepo) Create(tx interface{}, transaction *domain.Transaction) error {
	m.transactions = append(m.transactions, *transaction)
	return nil
}

func (m *mockTransactionRepo) GetByCustomerNIK(nik string) ([]domain.Transaction, error) {
	var result []domain.Transaction
	for _, tx := range m.transactions {
		if tx.CustomerNIK == nik {
			result = append(result, tx)
		}
	}
	return result, nil
}

func (m *mockTransactionRepo) GetByContractNumber(contractNumber string) (*domain.Transaction, error) {
	for _, tx := range m.transactions {
		if tx.ContractNumber == contractNumber {
			return &tx, nil
		}
	}
	return nil, errors.New("transaction not found")
}

type mockTxManager struct{}

func (m *mockTxManager) WithTransaction(fn func(tx interface{}) error) error {
	return fn(nil)
}

func TestRegisterCustomer(t *testing.T) {
	customerRepo := &mockCustomerRepo{customers: make(map[string]*domain.Customer)}
	txRepo := &mockTransactionRepo{}
	txManager := &mockTxManager{}

	usecase := NewCustomerUsecase(customerRepo, txRepo, txManager)

	customer := &domain.Customer{
		NIK:         "1234567890123456",
		FullName:    "Muhammad Kautsar Panggawa",
		LegalName:   "Muhammad Kautsar Panggawa",
		BirthPlace:  "Jakarta",
		BirthDate:   time.Now().AddDate(-30, 0, 0),
		Salary:      5000000,
		Limit1Month: 100000,
		Limit2Month: 200000,
		Limit3Month: 500000,
		Limit6Month: 700000,
	}

	err := usecase.RegisterCustomer(customer)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	err = usecase.RegisterCustomer(customer)
	if err == nil {
		t.Error("Expected error for duplicate NIK, got nil")
	}
}

func TestCreateTransaction_Success(t *testing.T) {
	customerRepo := &mockCustomerRepo{
		customers: map[string]*domain.Customer{
			"1234567890123456": {
				NIK:         "1234567890123456",
				Limit1Month: 100000,
				Limit2Month: 200000,
				Limit3Month: 500000,
				Limit6Month: 700000,
			},
		},
	}
	txRepo := &mockTransactionRepo{}
	txManager := &mockTxManager{}

	usecase := NewCustomerUsecase(customerRepo, txRepo, txManager)

	req := &domain.TransactionRequest{
		CustomerNIK:    "1234567890123456",
		OTR:            80000,
		AdminFee:       5000,
		AssetName:      "Kulkas Samsung",
		TenorMonths:    1,
		ContractNumber: "CTR001",
	}

	transaction, err := usecase.CreateTransaction(req)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if transaction.InstallmentAmount <= 0 {
		t.Error("Expected positive installment amount")
	}

	customer, _ := customerRepo.GetByNIK("1234567890123456")
	expectedLimit := 100000 - 85000
	if customer.Limit1Month != float64(expectedLimit) {
		t.Errorf("Expected limit %f, got %f", float64(expectedLimit), customer.Limit1Month)
	}
}

func TestCreateTransaction_InsufficientLimit(t *testing.T) {
	customerRepo := &mockCustomerRepo{
		customers: map[string]*domain.Customer{
			"1234567890123456": {
				NIK:         "1234567890123456",
				Limit1Month: 50000,
			},
		},
	}
	txRepo := &mockTransactionRepo{}
	txManager := &mockTxManager{}

	usecase := NewCustomerUsecase(customerRepo, txRepo, txManager)

	req := &domain.TransactionRequest{
		CustomerNIK:    "1234567890123456",
		OTR:            80000,
		AdminFee:       5000,
		AssetName:      "Kulkas Samsung",
		TenorMonths:    1,
		ContractNumber: "CTR001",
	}

	_, err := usecase.CreateTransaction(req)
	if err == nil {
		t.Error("Expected insufficient limit error, got nil")
	}
}

func TestGetInterestRate(t *testing.T) {
	customerRepo := &mockCustomerRepo{customers: make(map[string]*domain.Customer)}
	txRepo := &mockTransactionRepo{}
	txManager := &mockTxManager{}

	uc := NewCustomerUsecase(customerRepo, txRepo, txManager).(*customerUsecase)

	tests := []struct {
		tenor    int
		expected float64
	}{
		{1, 0.05},
		{2, 0.08},
		{3, 0.10},
		{6, 0.15},
	}

	for _, tt := range tests {
		rate := uc.getInterestRate(tt.tenor)
		if rate != tt.expected {
			t.Errorf("For tenor %d, expected rate %f, got %f", tt.tenor, tt.expected, rate)
		}
	}
}
