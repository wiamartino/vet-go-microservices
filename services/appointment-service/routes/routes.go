package routes

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/vet-go/appointment-service/controllers"
	"github.com/vet-go/appointment-service/middlewares"
	"github.com/vet-go/shared/events"
)

// SetupRouter configures all routes for the appointment service
func SetupRouter(
	appointmentCtrl *controllers.AppointmentController,
	vetCtrl *controllers.VeterinarianController,
	eventHandlers map[string]events.HandlerFunc,
) *gin.Engine {
	router := gin.Default()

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

	auth := middlewares.AuthMiddleware()

	// Events from other services; not routed by the API gateway.
	router.POST(events.Path, auth, middlewares.RequireRole(events.RoleService), events.Handler(eventHandlers))

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Protected routes (require authentication)
		protected := v1.Group("")
		protected.Use(auth)
		{
			// Veterinarian routes
			vets := protected.Group("/veterinarians")
			{
				vets.GET("", vetCtrl.ListVeterinarians)
				vets.GET("/active", vetCtrl.ListActiveVeterinarians)
				vets.GET("/specialty", vetCtrl.GetVeterinariansBySpecialty)
				vets.GET("/:id", vetCtrl.GetVeterinarian)
				vets.POST("", vetCtrl.CreateVeterinarian)
				vets.PUT("/:id", vetCtrl.UpdateVeterinarian)
				vets.DELETE("/:id", vetCtrl.DeleteVeterinarian)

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
				appointments.POST("", appointmentCtrl.CreateAppointment)
				appointments.PUT("/:id", appointmentCtrl.UpdateAppointment)
				appointments.PATCH("/:id/status", appointmentCtrl.UpdateAppointmentStatus)
				appointments.DELETE("/:id", appointmentCtrl.DeleteAppointment)
			}

			// Nested appointment routes under pet
			protected.GET("/pets/:petId/appointments", appointmentCtrl.GetAppointmentsByPet)

			// Nested appointment routes under client
			protected.GET("/clients/:clientId/appointments", appointmentCtrl.GetAppointmentsByClient)
		}
	}

	return router
}
