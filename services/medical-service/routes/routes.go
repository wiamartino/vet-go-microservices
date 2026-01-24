package routes

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/vet-go/medical-service/controllers"
	"github.com/vet-go/medical-service/middlewares"
)

func SetupRouter(medicalCtrl *controllers.MedicalRecordController) *gin.Engine {
	router := gin.Default()

	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	router.Use(cors.New(config))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy", "service": "medical-service"})
	})

	v1 := router.Group("/api/v1")
	{
		protected := v1.Group("")
		protected.Use(middlewares.AuthMiddleware())
		{
			protected.GET("/medical-records", medicalCtrl.ListRecords)
			protected.GET("/medical-records/:id", medicalCtrl.GetRecord)
			protected.GET("/pets/:petId/medical-records", medicalCtrl.GetRecordsByPet)
			protected.POST("/medical-records", medicalCtrl.CreateRecord)
			protected.PUT("/medical-records/:id", medicalCtrl.UpdateRecord)
			protected.DELETE("/medical-records/:id", medicalCtrl.DeleteRecord)
		}
	}

	return router
}
