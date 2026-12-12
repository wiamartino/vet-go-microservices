package routes

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/vet-go/client-service/controllers"
	"github.com/vet-go/client-service/middlewares"
	"github.com/vet-go/shared/auth"
	"github.com/vet-go/shared/response"
)

// SetupRouter configures all routes for the client service
func SetupRouter(
	clientCtrl *controllers.ClientController,
	petCtrl *controllers.PetController,
	allergyCtrl *controllers.AllergyController,
) *gin.Engine {
	router := gin.Default()
	router.NoRoute(response.RouteNotFound)

	// CORS configuration
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	router.Use(cors.New(config))

	// Health check endpoint (no auth required)
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "client-service",
		})
	})

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Public routes (if any in the future)
		// public := v1.Group("")
		// {
		// }

		// Protected routes (require authentication)
		// Every route needs a staff account; writes are limited by role
		// and deletes are admin only.
		protected := v1.Group("")
		protected.Use(middlewares.AuthMiddleware(), middlewares.RequireRole(auth.StaffRoles...))
		frontDesk := middlewares.RequireRole(auth.RoleAdmin, auth.RoleReceptionist)
		staff := middlewares.RequireRole(auth.StaffRoles...)
		admin := middlewares.RequireRole(auth.RoleAdmin)
		{
			// Client routes
			clients := protected.Group("/clients")
			{
				clients.GET("", clientCtrl.ListClients)
				clients.GET("/:id", clientCtrl.GetClient)
				clients.POST("", frontDesk, clientCtrl.CreateClient)
				clients.PUT("/:id", frontDesk, clientCtrl.UpdateClient)
				clients.DELETE("/:id", admin, clientCtrl.DeleteClient)

				// Nested pet routes under client
				clients.GET("/:id/pets", petCtrl.GetPetsByClient)
			}

			// Pet routes
			pets := protected.Group("/pets")
			{
				pets.GET("", petCtrl.ListPets)
				pets.GET("/:id", petCtrl.GetPet)
				pets.POST("", frontDesk, petCtrl.CreatePet)
				pets.PUT("/:id", frontDesk, petCtrl.UpdatePet)
				pets.DELETE("/:id", admin, petCtrl.DeletePet)

				// Nested allergy routes under pet
				pets.GET("/:id/allergies", allergyCtrl.GetAllergiesByPet)
				pets.GET("/:id/allergies/active", allergyCtrl.GetActiveAllergiesByPet)
			}

			// Allergy routes
			allergies := protected.Group("/allergies")
			{
				allergies.GET("", allergyCtrl.GetAllergies)
				allergies.GET("/severity", allergyCtrl.GetAllergiesBySeverity)
				allergies.GET("/:id", allergyCtrl.GetAllergy)
				allergies.POST("", staff, allergyCtrl.CreateAllergy)
				allergies.PUT("/:id", staff, allergyCtrl.UpdateAllergy)
				allergies.PATCH("/:id/deactivate", staff, allergyCtrl.DeactivateAllergy)
				allergies.PATCH("/:id/reactivate", staff, allergyCtrl.ReactivateAllergy)
				allergies.DELETE("/:id", admin, allergyCtrl.DeleteAllergy)
			}
		}
	}

	return router
}
