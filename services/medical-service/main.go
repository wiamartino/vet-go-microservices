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

	medicalRecordRepo := repositories.NewMedicalRecordRepository(db)
	medicalRecordService := application.NewMedicalRecordService(medicalRecordRepo)
	medicalRecordController := controllers.NewMedicalRecordController(medicalRecordService)

	router := routes.SetupRouter(medicalRecordController)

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
