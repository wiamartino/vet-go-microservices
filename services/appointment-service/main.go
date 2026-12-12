package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"

	"github.com/vet-go/appointment-service/application"
	"github.com/vet-go/appointment-service/controllers"
	"github.com/vet-go/appointment-service/infrastructure/database"
	"github.com/vet-go/appointment-service/infrastructure/repositories"
	"github.com/vet-go/appointment-service/routes"
	"github.com/vet-go/shared/events"
	sharedLogging "github.com/vet-go/shared/logging"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		logrus.Warn("No .env file found, using environment variables")
	}

	// Setup logging
	sharedLogging.SetupLogging()

	logrus.Info("Starting Appointment Service...")

	// Connect to database
	db, err := database.Connect()
	if err != nil {
		logrus.WithError(err).Fatal("Failed to connect to database")
	}

	// Run migrations
	if err := database.Migrate(db); err != nil {
		logrus.WithError(err).Fatal("Failed to run migrations")
	}

	// Initialize repositories
	appointmentRepo := repositories.NewAppointmentRepository(db)
	vetRepo := repositories.NewVeterinarianRepository(db)

	// Initialize services
	clientServiceURL := os.Getenv("CLIENT_SERVICE_URL")
	if clientServiceURL == "" {
		clientServiceURL = "http://localhost:8082"
	}
	appointmentService := application.NewAppointmentService(appointmentRepo, vetRepo, application.NewHTTPPetChecker(clientServiceURL))
	vetService := application.NewVeterinarianService(vetRepo, appointmentRepo)

	// Initialize controllers
	appointmentController := controllers.NewAppointmentController(appointmentService)
	vetController := controllers.NewVeterinarianController(vetService)

	// Setup router
	router := routes.SetupRouter(appointmentController, vetController, map[string]events.HandlerFunc{
		events.PetDeleted: appointmentService.HandlePetDeleted,
	})

	// Get server port from environment
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8083"
	}

	// Start server
	address := fmt.Sprintf(":%s", port)
	logrus.Infof("Appointment Service listening on %s", address)
	if err := router.Run(address); err != nil {
		logrus.WithError(err).Fatal("Failed to start server")
	}
}
