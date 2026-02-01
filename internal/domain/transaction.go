package domain

import "time"

type Transaction struct {
	ID                uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	CustomerNIK       string    `gorm:"column:customer_nik;index" json:"customer_nik"`
	ContractNumber    string    `gorm:"column:contract_number;uniqueIndex" json:"contract_number"`
	OTR               float64   `gorm:"column:otr" json:"otr"`
	AdminFee          float64   `gorm:"column:admin_fee" json:"admin_fee"`
	InstallmentAmount float64   `gorm:"column:installment_amount" json:"installment_amount"`
	InterestAmount    float64   `gorm:"column:interest_amount" json:"interest_amount"`
	AssetName         string    `gorm:"column:asset_name" json:"asset_name"`
	TenorMonths       int       `gorm:"column:tenor_months" json:"tenor_months"`
	CreatedAt         time.Time `gorm:"column:created_at" json:"created_at"`
}

func (Transaction) TableName() string {
	return "transactions"
}

type TransactionRequest struct {
	CustomerNIK    string  `json:"customer_nik" binding:"required"`
	OTR            float64 `json:"otr" binding:"required,gt=0"`
	AdminFee       float64 `json:"admin_fee" binding:"required,gte=0"`
	AssetName      string  `json:"asset_name" binding:"required"`
	TenorMonths    int     `json:"tenor_months" binding:"required,oneof=1 2 3 6"`
	ContractNumber string  `json:"contract_number" binding:"required"`
}

type TransactionRepository interface {
	Create(tx interface{}, transaction *Transaction) error
	GetByCustomerNIK(nik string) ([]Transaction, error)
	GetByContractNumber(contractNumber string) (*Transaction, error)
}

type TransactionManager interface {
	WithTransaction(fn func(tx interface{}) error) error
}
