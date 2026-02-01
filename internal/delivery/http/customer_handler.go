package http

import (
	"fintech-multifinance-api/internal/domain"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CustomerHandler struct {
	customerUsecase domain.CustomerUsecase
	txRepo          domain.TransactionRepository
}

func NewCustomerHandler(customerUsecase domain.CustomerUsecase, txRepo domain.TransactionRepository) *CustomerHandler {
	return &CustomerHandler{
		customerUsecase: customerUsecase,
		txRepo:          txRepo,
	}
}

func (h *CustomerHandler) RegisterCustomer(c *gin.Context) {
	var customer domain.Customer
	err := c.ShouldBindJSON(&customer)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = h.customerUsecase.RegisterCustomer(&customer)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Customer registered successfully",
		"data":    customer,
	})
}

func (h *CustomerHandler) GetCustomerProfile(c *gin.Context) {
	nik := c.Param("nik")

	customer, err := h.customerUsecase.GetCustomerProfile(nik)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": customer})
}

func (h *CustomerHandler) CreateTransaction(c *gin.Context) {
	var req domain.TransactionRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	nik := c.Param("nik")
	req.CustomerNIK = nik

	transaction, err := h.customerUsecase.CreateTransaction(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Transaction created successfully",
		"data":    transaction,
	})
}

func (h *CustomerHandler) GetCustomerTransactions(c *gin.Context) {
	nik := c.Param("nik")

	transactions, err := h.txRepo.GetByCustomerNIK(nik)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": transactions})
}
