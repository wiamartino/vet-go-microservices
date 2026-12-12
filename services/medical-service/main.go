package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"

	"github.com/vet-go/medical-service/application"
	"github.com/vet-go/medical-service/controllers"
	"github.com/vet-go/medical-service/infrastructure/database"
	"github.com/vet-go/medical-service/infrastructure/repositories"
	"github.com/vet-go/medical-service/routes"
	"github.com/vet-go/shared/events"
	sharedLogging "github.com/vet-go/shared/logging"
)

func main() {
	if err := godotenv.Load(); err != nil {
		logrus.Warn("No .env file found, using environment variables")
	}

	sharedLogging.SetupLogging()
	logrus.Info("Starting Medical Service...")

	db, err := database.Connect()
	if err != nil {
		logrus.WithError(err).Fatal("Failed to connect to database")
	}

	if err := database.Migrate(db); err != nil {
		logrus.WithError(err).Fatal("Failed to run migrations")
	}

	clientServiceURL := os.Getenv("CLIENT_SERVICE_URL")
	if clientServiceURL == "" {
		clientServiceURL = "http://localhost:8082"
	}
	appointmentServiceURL := os.Getenv("APPOINTMENT_SERVICE_URL")
	if appointmentServiceURL == "" {
		appointmentServiceURL = "http://localhost:8083"
	}
	refs := application.NewHTTPReferences(clientServiceURL, appointmentServiceURL)

	recordRepo := repositories.NewMedicalRecordRepository(db)
	recordService := application.NewMedicalRecordService(recordRepo, refs)
	router := routes.SetupRouter(routes.Controllers{
		MedicalRecords: controllers.NewMedicalRecordController(recordService),
		Treatments:     controllers.NewTreatmentController(application.NewTreatmentService(repositories.NewTreatmentRepository(db), recordRepo)),
		Medications:    controllers.NewMedicationController(application.NewMedicationService(repositories.NewMedicationRepository(db), recordRepo)),
		Vaccinations:   controllers.NewVaccinationController(application.NewVaccinationService(repositories.NewVaccinationRepository(db), recordRepo, refs)),
		Surgeries:      controllers.NewSurgeryController(application.NewSurgeryService(repositories.NewSurgeryRepository(db), recordRepo, refs)),
	}, map[string]events.HandlerFunc{
		events.PetDeleted: recordService.HandlePetDeleted,
	})

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8084"
	}

	address := fmt.Sprintf(":%s", port)
	logrus.Infof("Medical Service listening on %s", address)
	if err := router.Run(address); err != nil {
		logrus.WithError(err).Fatal("Failed to start server")
	}
}
