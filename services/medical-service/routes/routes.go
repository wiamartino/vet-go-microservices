package routes

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/vet-go/medical-service/controllers"
	"github.com/vet-go/medical-service/middlewares"
	"github.com/vet-go/shared/auth"
	"github.com/vet-go/shared/events"
	"github.com/vet-go/shared/response"
)

// Controllers groups the handlers the router dispatches to.
type Controllers struct {
	MedicalRecords *controllers.MedicalRecordController
	Treatments     *controllers.TreatmentController
	Medications    *controllers.MedicationController
	Vaccinations   *controllers.VaccinationController
	Surgeries      *controllers.SurgeryController
}

// SetupRouter builds the router: the API under /api/v1 and the endpoint
// receiving events from other services, both behind authentication.
func SetupRouter(ctrls Controllers, eventHandlers map[string]events.HandlerFunc) *gin.Engine {
	router := gin.Default()
	router.NoRoute(response.RouteNotFound)

	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	router.Use(cors.New(config))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy", "service": "medical-service"})
	})

	authenticate := middlewares.AuthMiddleware()

	// Events from other services; not routed by the API gateway.
	router.POST(events.Path, authenticate, middlewares.RequireRole(events.RoleService), events.Handler(eventHandlers))

	protected := router.Group("/api/v1")
	// Every route needs a staff account.
	protected.Use(authenticate, middlewares.RequireRole(auth.StaffRoles...))
	RegisterRoutes(protected, ctrls)

	return router
}

// RegisterRoutes adds the API routes, with their role checks, to group.
func RegisterRoutes(group *gin.RouterGroup, ctrls Controllers) {
	// Medical history is written by veterinarians (and admins); deletes
	// are admin only.
	clinical := middlewares.RequireRole(auth.RoleAdmin, auth.RoleVeterinarian)
	admin := middlewares.RequireRole(auth.RoleAdmin)

	records := group.Group("/medical-records")
	{
		records.GET("", ctrls.MedicalRecords.ListRecords)
		records.GET("/:id", ctrls.MedicalRecords.GetRecord)
		records.POST("", clinical, ctrls.MedicalRecords.CreateRecord)
		records.PUT("/:id", clinical, ctrls.MedicalRecords.UpdateRecord)
		records.DELETE("/:id", admin, ctrls.MedicalRecords.DeleteRecord)
	}

	treatments := group.Group("/treatments")
	{
		treatments.GET("", ctrls.Treatments.List)
		treatments.GET("/:id", ctrls.Treatments.Get)
		treatments.POST("", clinical, ctrls.Treatments.Create)
		treatments.PUT("/:id", clinical, ctrls.Treatments.Update)
		treatments.DELETE("/:id", admin, ctrls.Treatments.Delete)
	}

	medications := group.Group("/medications")
	{
		medications.GET("", ctrls.Medications.List)
		medications.GET("/:id", ctrls.Medications.Get)
		medications.POST("", clinical, ctrls.Medications.Create)
		medications.PUT("/:id", clinical, ctrls.Medications.Update)
		medications.DELETE("/:id", admin, ctrls.Medications.Delete)
	}

	vaccinations := group.Group("/vaccinations")
	{
		vaccinations.GET("", ctrls.Vaccinations.List)
		vaccinations.GET("/due", ctrls.Vaccinations.ListDue)
		vaccinations.GET("/overdue", ctrls.Vaccinations.ListOverdue)
		vaccinations.GET("/:id", ctrls.Vaccinations.Get)
		vaccinations.POST("", clinical, ctrls.Vaccinations.Create)
		vaccinations.PUT("/:id", clinical, ctrls.Vaccinations.Update)
		vaccinations.PATCH("/:id/complete", clinical, ctrls.Vaccinations.Complete)
		vaccinations.PATCH("/:id/cancel", clinical, ctrls.Vaccinations.Cancel)
		vaccinations.DELETE("/:id", admin, ctrls.Vaccinations.Delete)
	}

	surgeries := group.Group("/surgeries")
	{
		surgeries.GET("", ctrls.Surgeries.List)
		surgeries.GET("/status", ctrls.Surgeries.ListByStatus)
		surgeries.GET("/scheduled", ctrls.Surgeries.ListScheduled)
		surgeries.GET("/:id", ctrls.Surgeries.Get)
		surgeries.POST("", clinical, ctrls.Surgeries.Create)
		surgeries.PUT("/:id", clinical, ctrls.Surgeries.Update)
		surgeries.PATCH("/:id/start", clinical, ctrls.Surgeries.Start)
		surgeries.PATCH("/:id/complete", clinical, ctrls.Surgeries.Complete)
		surgeries.PATCH("/:id/cancel", clinical, ctrls.Surgeries.Cancel)
		surgeries.DELETE("/:id", admin, ctrls.Surgeries.Delete)
	}

	// A pet's medical history. Pets themselves live in client-service; the
	// gateway sends these sub-resources here.
	pets := group.Group("/pets/:id")
	{
		pets.GET("/medical-records", ctrls.MedicalRecords.GetRecordsByPet)
		pets.GET("/vaccinations", ctrls.Vaccinations.ListByPet)
		pets.GET("/surgeries", ctrls.Surgeries.ListByPet)
	}
}
