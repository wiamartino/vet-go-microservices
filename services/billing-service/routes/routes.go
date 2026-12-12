package routes

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"billing-service/controllers"
	"billing-service/middlewares"
	"github.com/vet-go/shared/auth"
	"github.com/vet-go/shared/events"
	"github.com/vet-go/shared/response"
)

func SetupRoutes(
	invoiceCtrl *controllers.InvoiceController,
	paymentCtrl *controllers.PaymentController,
	eventHandlers map[string]events.HandlerFunc,
) *gin.Engine {
	router := gin.Default()
	router.NoRoute(response.RouteNotFound)

	// CORS configuration
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	router.Use(cors.New(config))

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "billing-service",
		})
	})

	authenticate := middlewares.AuthMiddleware()

	// Events from other services; not routed by the API gateway.
	router.POST(events.Path, authenticate, middlewares.RequireRole(events.RoleService), events.Handler(eventHandlers))

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Every route needs a staff account. Invoices and payments are
		// written by receptionists (and admins); deletes are admin only.
		protected := v1.Group("")
		protected.Use(authenticate, middlewares.RequireRole(auth.StaffRoles...))
		frontDesk := middlewares.RequireRole(auth.RoleAdmin, auth.RoleReceptionist)
		admin := middlewares.RequireRole(auth.RoleAdmin)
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
				invoices.POST("", frontDesk, invoiceCtrl.CreateInvoice)
				invoices.GET("", invoiceCtrl.GetAllInvoices)
				invoices.GET("/:id", invoiceCtrl.GetInvoice)
				invoices.PUT("/:id", frontDesk, invoiceCtrl.UpdateInvoice)
				invoices.DELETE("/:id", admin, invoiceCtrl.DeleteInvoice)
				invoices.PATCH("/:id/cancel", frontDesk, invoiceCtrl.CancelInvoice)
				invoices.GET("/status/:status", invoiceCtrl.GetInvoicesByStatus)
				invoices.GET("/overdue", invoiceCtrl.GetOverdueInvoices)

				// Payments by invoice
				invoices.GET("/:id/payments", paymentCtrl.GetPaymentsByInvoice)
			}

			// Payment routes
			payments := protected.Group("/payments")
			{
				payments.POST("", frontDesk, paymentCtrl.CreatePayment)
				payments.GET("", paymentCtrl.GetAllPayments)
				payments.GET("/:id", paymentCtrl.GetPayment)
				payments.PUT("/:id", frontDesk, paymentCtrl.UpdatePayment)
				payments.DELETE("/:id", admin, paymentCtrl.DeletePayment)
			}
		}
	}

	return router
}
