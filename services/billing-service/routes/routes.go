package routes

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"billing-service/controllers"
	"billing-service/middlewares"
)

func SetupRoutes(
	invoiceCtrl *controllers.InvoiceController,
	paymentCtrl *controllers.PaymentController,
) *gin.Engine {
	router := gin.Default()

	// CORS configuration
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	router.Use(cors.New(config))

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "billing-service",
		})
	})

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Protected routes (require authentication)
		protected := v1.Group("")
		protected.Use(middlewares.AuthMiddleware())
		{
			// Client routes
			clients := protected.Group("/clients")
			{
				clients.GET("/:id/invoices", invoiceCtrl.GetInvoicesByClient)
			}

			// Pet routes
			pets := protected.Group("/pets")
			{
				pets.GET("/:id/invoices", invoiceCtrl.GetInvoicesByPet)
			}

			// Invoice routes
			invoices := protected.Group("/invoices")
			{
				invoices.POST("", invoiceCtrl.CreateInvoice)
				invoices.GET("", invoiceCtrl.GetAllInvoices)
				invoices.GET("/:id", invoiceCtrl.GetInvoice)
				invoices.PUT("/:id", invoiceCtrl.UpdateInvoice)
				invoices.DELETE("/:id", invoiceCtrl.DeleteInvoice)
				invoices.PATCH("/:id/cancel", invoiceCtrl.CancelInvoice)
				invoices.GET("/status/:status", invoiceCtrl.GetInvoicesByStatus)
				invoices.GET("/overdue", invoiceCtrl.GetOverdueInvoices)

				// Payments by invoice
				invoices.GET("/:id/payments", paymentCtrl.GetPaymentsByInvoice)
			}

			// Payment routes
			payments := protected.Group("/payments")
			{
				payments.POST("", paymentCtrl.CreatePayment)
				payments.GET("", paymentCtrl.GetAllPayments)
				payments.GET("/:id", paymentCtrl.GetPayment)
				payments.PUT("/:id", paymentCtrl.UpdatePayment)
				payments.DELETE("/:id", paymentCtrl.DeletePayment)
			}
		}
	}

	return router
}
