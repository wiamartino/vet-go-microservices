package routes

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/vet-go/auth-service/controllers"
	"github.com/vet-go/shared/health"
)

// SetupRouter configures routes for the auth service
func SetupRouter(authController *controllers.AuthController) *gin.Engine {
	r := gin.Default()

	// CORS
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"*"}
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	r.Use(cors.New(config))

	// Health check
	r.GET("/health", health.HealthHandler("auth-service", "1.0.0"))

	// API v1 routes
	v1 := r.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authController.Register)
			auth.POST("/login", authController.Login)
			auth.POST("/refresh", authController.RefreshToken)
			auth.GET("/validate", authController.ValidateToken) // Internal endpoint
		}
	}

	return r
}
