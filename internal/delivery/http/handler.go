package http

import (
	"fintech-multifinance-api/internal/middleware"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	customerHandler *CustomerHandler
}

func NewHandler(customerHandler *CustomerHandler) *Handler {
	return &Handler{
		customerHandler: customerHandler,
	}
}

func (h *Handler) SetupRouter() *gin.Engine {
	router := gin.New()

	router.Use(middleware.Logger())
	router.Use(middleware.Recovery())
	router.Use(middleware.RateLimiter(100))

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	api := router.Group("/api/v1")
	{
		customers := api.Group("/customers")
		{
			customers.POST("", h.customerHandler.RegisterCustomer)
			customers.GET("/:nik", h.customerHandler.GetCustomerProfile)
			customers.POST("/:nik/transactions", h.customerHandler.CreateTransaction)
			customers.GET("/:nik/transactions", h.customerHandler.GetCustomerTransactions)
		}
	}

	return router
}
