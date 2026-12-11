package routes

import (
	"net/http"
	"strings"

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

	// API routes - route to appropriate microservices.
	//
	// Most resources live entirely in one service, but some nested
	// resources under /clients/:id and /pets/:id are owned by other
	// services (e.g. /pets/:id/medical-records lives in medical-service),
	// so those prefixes are dispatched on their sub-resource segment.
	api := router.Group("/api/v1")
	{
		// Auth Service routes (no auth required for login/register)
		mount(api, "/auth", authProxy.ProxyRequest)

		// Client Service routes (with cross-service nested resources)
		mount(api, "/clients", dispatchBySubResource(clientProxy.ProxyRequest, map[string]gin.HandlerFunc{
			"appointments": appointmentProxy.ProxyRequest,
			"invoices":     billingProxy.ProxyRequest,
		}))
		mount(api, "/pets", dispatchBySubResource(clientProxy.ProxyRequest, map[string]gin.HandlerFunc{
			"medical-records": medicalProxy.ProxyRequest,
			"appointments":    appointmentProxy.ProxyRequest,
			"invoices":        billingProxy.ProxyRequest,
		}))
		mount(api, "/allergies", clientProxy.ProxyRequest)

		// Appointment Service routes
		mount(api, "/appointments", appointmentProxy.ProxyRequest)
		mount(api, "/veterinarians", appointmentProxy.ProxyRequest)

		// Medical Service routes
		mount(api, "/medical-records", medicalProxy.ProxyRequest)

		// Not yet implemented by any microservice (they exist only in the
		// monolith). Answer explicitly instead of proxying to a 404.
		for _, prefix := range []string{"/treatments", "/medications", "/vaccinations", "/surgeries"} {
			mount(api, prefix, notImplemented)
		}

		// Billing Service routes
		mount(api, "/invoices", billingProxy.ProxyRequest)
		mount(api, "/payments", billingProxy.ProxyRequest)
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

// mount registers handler for both the bare collection path (e.g. /clients)
// and everything below it (e.g. /clients/1/pets), avoiding a trailing-slash
// redirect round-trip for collection requests.
func mount(group *gin.RouterGroup, prefix string, handler gin.HandlerFunc) {
	group.Any(prefix, handler)
	group.Any(prefix+"/*path", handler)
}

// dispatchBySubResource routes /<prefix>/:id/<sub>[/...] to the handler
// registered for <sub>, and every other request to defaultHandler.
func dispatchBySubResource(defaultHandler gin.HandlerFunc, bySub map[string]gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		// c.Param("path") is "" for the bare prefix, else "/<id>[/<sub>...]".
		segments := strings.Split(strings.Trim(c.Param("path"), "/"), "/")
		if len(segments) >= 2 {
			if h, ok := bySub[segments[1]]; ok {
				h(c)
				return
			}
		}
		defaultHandler(c)
	}
}

func notImplemented(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{
		"success": false,
		"message": "This resource is not available through the microservices gateway yet",
		"path":    c.Request.URL.Path,
	})
}
