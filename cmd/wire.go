//go:build wireinject
// +build wireinject

package main

import (
	"fintech-multifinance-api/internal/delivery/http"
	"fintech-multifinance-api/internal/domain"
	"fintech-multifinance-api/internal/repository"
	"fintech-multifinance-api/internal/usecase"
	"fintech-multifinance-api/pkg/database"

	"github.com/gin-gonic/gin"
	"github.com/google/wire"
	"gorm.io/gorm"
)

func InitializeApp() (*gin.Engine, error) {
	wire.Build(
		database.NewPostgresDB,
		provideCustomerRepository,
		provideTransactionRepository,
		provideTransactionManager,
		provideCustomerUsecase,
		http.NewCustomerHandler,
		http.NewHandler,
		provideRouter,
	)
	return nil, nil
}

func provideCustomerRepository(db *gorm.DB) domain.CustomerRepository {
	return repository.NewCustomerRepository(db)
}

func provideTransactionRepository(db *gorm.DB) domain.TransactionRepository {
	return repository.NewTransactionRepository(db)
}

func provideTransactionManager(db *gorm.DB) domain.TransactionManager {
	return repository.NewTransactionManager(db)
}

func provideCustomerUsecase(
	customerRepo domain.CustomerRepository,
	txRepo domain.TransactionRepository,
	txManager domain.TransactionManager,
) domain.CustomerUsecase {
	return usecase.NewCustomerUsecase(customerRepo, txRepo, txManager)
}

func provideRouter(handler *http.Handler) *gin.Engine {
	return handler.SetupRouter()
}
