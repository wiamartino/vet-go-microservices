package routes

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/vet-go/appointment-service/controllers"
	"github.com/vet-go/appointment-service/middlewares"
	"github.com/vet-go/shared/auth"
	"github.com/vet-go/shared/events"
	"github.com/vet-go/shared/response"
)

// SetupRouter configures all routes for the appointment service
func SetupRouter(
	appointmentCtrl *controllers.AppointmentController,
	vetCtrl *controllers.VeterinarianController,
	eventHandlers map[string]events.HandlerFunc,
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
			"service": "appointment-service",
		})
	})

	authenticate := middlewares.AuthMiddleware()

	// Events from other services; not routed by the API gateway.
	router.POST(events.Path, authenticate, middlewares.RequireRole(events.RoleService), events.Handler(eventHandlers))

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Protected routes (require authentication)
		// Every route needs a staff account. Any staff member books
		// appointments; veterinarian profiles and deletes are admin only.
		protected := v1.Group("")
		protected.Use(authenticate, middlewares.RequireRole(auth.StaffRoles...))
		staff := middlewares.RequireRole(auth.StaffRoles...)
		admin := middlewares.RequireRole(auth.RoleAdmin)
		{
			// Veterinarian routes
			vets := protected.Group("/veterinarians")
			{
				vets.GET("", vetCtrl.ListVeterinarians)
				vets.GET("/active", vetCtrl.ListActiveVeterinarians)
				vets.GET("/specialty", vetCtrl.GetVeterinariansBySpecialty)
				vets.GET("/:id", vetCtrl.GetVeterinarian)
				vets.POST("", admin, vetCtrl.CreateVeterinarian)
				vets.PUT("/:id", admin, vetCtrl.UpdateVeterinarian)
				vets.DELETE("/:id", admin, vetCtrl.DeleteVeterinarian)

				// Nested appointment routes under veterinarian
				vets.GET("/:id/appointments", appointmentCtrl.GetAppointmentsByVeterinarian)
			}

			// Appointment routes
			appointments := protected.Group("/appointments")
			{
				appointments.GET("", appointmentCtrl.ListAppointments)
				appointments.GET("/range", appointmentCtrl.GetAppointmentsByDateRange)
				appointments.GET("/status", appointmentCtrl.GetAppointmentsByStatus)
				appointments.GET("/:id", appointmentCtrl.GetAppointment)
				appointments.POST("", staff, appointmentCtrl.CreateAppointment)
				appointments.PUT("/:id", staff, appointmentCtrl.UpdateAppointment)
				appointments.PATCH("/:id/status", staff, appointmentCtrl.UpdateAppointmentStatus)
				appointments.DELETE("/:id", admin, appointmentCtrl.DeleteAppointment)
			}

			// Nested appointment routes under pet
			protected.GET("/pets/:petId/appointments", appointmentCtrl.GetAppointmentsByPet)

			// Nested appointment routes under client
			protected.GET("/clients/:clientId/appointments", appointmentCtrl.GetAppointmentsByClient)
		}
	}

	return router
}
