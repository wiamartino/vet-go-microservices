package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"

	"github.com/vet-go/client-service/application"
	"github.com/vet-go/client-service/controllers"
	"github.com/vet-go/client-service/infrastructure/database"
	"github.com/vet-go/client-service/infrastructure/repositories"
	"github.com/vet-go/client-service/routes"
	sharedLogging "github.com/vet-go/shared/logging"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		logrus.Warn("No .env file found, using environment variables")
	}

	// Setup logging
	sharedLogging.SetupLogging()

	logrus.Info("Starting Client Service...")

	// Connect to database
	db, err := database.ConnectDatabase()
	if err != nil {
		logrus.WithError(err).Fatal("Failed to connect to database")
	}

	// Initialize repositories
	clientRepo := repositories.NewClientRepository(db)
	petRepo := repositories.NewPetRepository(db)
	allergyRepo := repositories.NewAllergyRepository(db)

	// Initialize services
	clientService := application.NewClientService(clientRepo, petRepo)
	petService := application.NewPetService(petRepo, clientRepo)
	allergyService := application.NewAllergyService(allergyRepo, petRepo)

	// Initialize controllers
	clientController := controllers.NewClientController(clientService)
	petController := controllers.NewPetController(petService)
	allergyController := controllers.NewAllergyController(allergyService)

	// Setup router
	router := routes.SetupRouter(clientController, petController, allergyController)

	// Get server port from environment
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8082"
	}

	// Start server
	address := fmt.Sprintf(":%s", port)
	logrus.Infof("Client Service listening on %s", address)
	if err := router.Run(address); err != nil {
		logrus.WithError(err).Fatal("Failed to start server")
	}
}
