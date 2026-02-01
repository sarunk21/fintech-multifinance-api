package domain

import "time"

type Customer struct {
	NIK          string    `gorm:"primaryKey;column:nik" json:"nik"`
	FullName     string    `gorm:"column:full_name" json:"full_name"`
	LegalName    string    `gorm:"column:legal_name" json:"legal_name"`
	BirthPlace   string    `gorm:"column:birth_place" json:"birth_place"`
	BirthDate    time.Time `gorm:"column:birth_date" json:"birth_date"`
	Salary       float64   `gorm:"column:salary" json:"salary"`
	PhotoKTP     string    `gorm:"column:photo_ktp" json:"photo_ktp"`
	PhotoSelfie  string    `gorm:"column:photo_selfie" json:"photo_selfie"`
	Limit1Month  float64   `gorm:"column:limit_1month" json:"limit_1month"`
	Limit2Month  float64   `gorm:"column:limit_2month" json:"limit_2month"`
	Limit3Month  float64   `gorm:"column:limit_3month" json:"limit_3month"`
	Limit6Month  float64   `gorm:"column:limit_6month" json:"limit_6month"`
	CreatedAt    time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (Customer) TableName() string {
	return "customers"
}

type CustomerRepository interface {
	Create(tx interface{}, customer *Customer) error
	GetByNIK(nik string) (*Customer, error)
	UpdateLimit(tx interface{}, nik string, tenor int, newLimit float64) error
	CheckAvailableLimit(nik string, tenor int) (float64, error)
}

type CustomerUsecase interface {
	RegisterCustomer(customer *Customer) error
	GetCustomerProfile(nik string) (*Customer, error)
	CreateTransaction(req *TransactionRequest) (*Transaction, error)
}
