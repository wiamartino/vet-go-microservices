package routes

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/vet-go/auth-service/controllers"
	"github.com/vet-go/auth-service/middlewares"
	"github.com/vet-go/shared/auth"
	"github.com/vet-go/shared/health"
	"github.com/vet-go/shared/response"
)

// SetupRouter configures routes for the auth service
func SetupRouter(authController *controllers.AuthController) *gin.Engine {
	r := gin.Default()
	r.NoRoute(response.RouteNotFound)

	// CORS
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"*"}
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	r.Use(cors.New(config))

	// Health check
	r.GET("/health", health.HealthHandler("auth-service", "1.0.0"))

	v1 := r.Group("/api/v1")
	{
		// There is no public sign-up: accounts are created under /users.
		authGroup := v1.Group("/auth")
		{
			authGroup.POST("/login", authController.Login)
			authGroup.POST("/refresh", authController.RefreshToken)
			authGroup.GET("/validate", authController.ValidateToken)
		}

		// Account management is admin only.
		users := v1.Group("/users")
		users.Use(middlewares.AuthMiddleware(), middlewares.RequireRole(auth.RoleAdmin))
		{
			users.GET("", authController.ListUsers)
			users.POST("", authController.CreateUser)
			users.GET("/:id", authController.GetUser)
			users.PATCH("/:id/role", authController.ChangeRole)
			users.DELETE("/:id", authController.DeleteUser)
		}
	}

	return r
}
