package routes

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/vet-go/medical-service/controllers"
	"github.com/vet-go/medical-service/middlewares"
	"github.com/vet-go/shared/events"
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

	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	router.Use(cors.New(config))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy", "service": "medical-service"})
	})

	auth := middlewares.AuthMiddleware()

	// Events from other services; not routed by the API gateway.
	router.POST(events.Path, auth, middlewares.RequireRole(events.RoleService), events.Handler(eventHandlers))

	protected := router.Group("/api/v1")
	protected.Use(auth)
	RegisterRoutes(protected, ctrls)

	return router
}

// RegisterRoutes adds the API routes to group. It is separate from
// SetupRouter so tests can mount the routes without authentication.
func RegisterRoutes(group *gin.RouterGroup, ctrls Controllers) {
	records := group.Group("/medical-records")
	{
		records.GET("", ctrls.MedicalRecords.ListRecords)
		records.GET("/:id", ctrls.MedicalRecords.GetRecord)
		records.POST("", ctrls.MedicalRecords.CreateRecord)
		records.PUT("/:id", ctrls.MedicalRecords.UpdateRecord)
		records.DELETE("/:id", ctrls.MedicalRecords.DeleteRecord)
	}

	treatments := group.Group("/treatments")
	{
		treatments.GET("", ctrls.Treatments.List)
		treatments.GET("/:id", ctrls.Treatments.Get)
		treatments.POST("", ctrls.Treatments.Create)
		treatments.PUT("/:id", ctrls.Treatments.Update)
		treatments.DELETE("/:id", ctrls.Treatments.Delete)
	}

	medications := group.Group("/medications")
	{
		medications.GET("", ctrls.Medications.List)
		medications.GET("/:id", ctrls.Medications.Get)
		medications.POST("", ctrls.Medications.Create)
		medications.PUT("/:id", ctrls.Medications.Update)
		medications.DELETE("/:id", ctrls.Medications.Delete)
	}

	vaccinations := group.Group("/vaccinations")
	{
		vaccinations.GET("", ctrls.Vaccinations.List)
		vaccinations.GET("/due", ctrls.Vaccinations.ListDue)
		vaccinations.GET("/overdue", ctrls.Vaccinations.ListOverdue)
		vaccinations.GET("/:id", ctrls.Vaccinations.Get)
		vaccinations.POST("", ctrls.Vaccinations.Create)
		vaccinations.PUT("/:id", ctrls.Vaccinations.Update)
		vaccinations.PATCH("/:id/complete", ctrls.Vaccinations.Complete)
		vaccinations.PATCH("/:id/cancel", ctrls.Vaccinations.Cancel)
		vaccinations.DELETE("/:id", ctrls.Vaccinations.Delete)
	}

	surgeries := group.Group("/surgeries")
	{
		surgeries.GET("", ctrls.Surgeries.List)
		surgeries.GET("/status", ctrls.Surgeries.ListByStatus)
		surgeries.GET("/scheduled", ctrls.Surgeries.ListScheduled)
		surgeries.GET("/:id", ctrls.Surgeries.Get)
		surgeries.POST("", ctrls.Surgeries.Create)
		surgeries.PUT("/:id", ctrls.Surgeries.Update)
		surgeries.PATCH("/:id/start", ctrls.Surgeries.Start)
		surgeries.PATCH("/:id/complete", ctrls.Surgeries.Complete)
		surgeries.PATCH("/:id/cancel", ctrls.Surgeries.Cancel)
		surgeries.DELETE("/:id", ctrls.Surgeries.Delete)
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
