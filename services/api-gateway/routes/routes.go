package routes

import (
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"api-gateway/config"
	"api-gateway/middlewares"
	"api-gateway/proxy"
)

// SetupRoutes configures all routes for the API Gateway
func SetupRoutes(cfg *config.Config) *gin.Engine {
	router := gin.Default()

	// Add custom middlewares
	router.Use(middlewares.ErrorHandlerMiddleware())
	router.Use(middlewares.LoggingMiddleware())

	// CORS configuration
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	corsConfig.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	router.Use(cors.New(corsConfig))

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "api-gateway",
			"version": "1.0.0",
		})
	})

	// Service status endpoint
	router.GET("/api/status", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"services": gin.H{
				"auth":        cfg.AuthServiceURL,
				"client":      cfg.ClientServiceURL,
				"appointment": cfg.AppointmentServiceURL,
				"medical":     cfg.MedicalServiceURL,
				"billing":     cfg.BillingServiceURL,
			},
		})
	})

	// Create service proxies
	authProxy := proxy.NewServiceProxy("auth-service", cfg.AuthServiceURL)
	clientProxy := proxy.NewServiceProxy("client-service", cfg.ClientServiceURL)
	appointmentProxy := proxy.NewServiceProxy("appointment-service", cfg.AppointmentServiceURL)
	medicalProxy := proxy.NewServiceProxy("medical-service", cfg.MedicalServiceURL)
	billingProxy := proxy.NewServiceProxy("billing-service", cfg.BillingServiceURL)

	// API routes - route to appropriate microservices
	api := router.Group("/api/v1")
	{
		// Auth Service routes (no auth required for login/register)
		auth := api.Group("/auth")
		{
			auth.Any("/*path", authProxy.ProxyRequest)
		}

		// Client Service routes
		clients := api.Group("/clients")
		{
			clients.Any("/*path", clientProxy.ProxyRequest)
		}
		api.Any("/pets/*path", clientProxy.ProxyRequest)
		api.Any("/allergies/*path", clientProxy.ProxyRequest)

		// Appointment Service routes
		appointments := api.Group("/appointments")
		{
			appointments.Any("/*path", appointmentProxy.ProxyRequest)
		}
		api.Any("/veterinarians/*path", appointmentProxy.ProxyRequest)

		// Medical Service routes
		medicalRecords := api.Group("/medical-records")
		{
			medicalRecords.Any("/*path", medicalProxy.ProxyRequest)
		}
		api.Any("/treatments/*path", medicalProxy.ProxyRequest)
		api.Any("/medications/*path", medicalProxy.ProxyRequest)
		api.Any("/vaccinations/*path", medicalProxy.ProxyRequest)
		api.Any("/surgeries/*path", medicalProxy.ProxyRequest)

		// Billing Service routes
		invoices := api.Group("/invoices")
		{
			invoices.Any("/*path", billingProxy.ProxyRequest)
		}
		api.Any("/payments/*path", billingProxy.ProxyRequest)
	}

	// Catch-all for unmatched routes
	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Route not found",
			"path":    c.Request.URL.Path,
		})
	})

	return router
}
