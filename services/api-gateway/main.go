package main

import (
	"fmt"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"

	"api-gateway/config"
	"api-gateway/routes"
)

func main() {
	// Load .env file (optional)
	if err := godotenv.Load(); err != nil {
		logrus.Warn("No .env file found, using environment variables")
	}

	// Load configuration
	cfg := config.LoadConfig()

	// Configure logging
	level, err := logrus.ParseLevel(cfg.LogLevel)
	if err != nil {
		level = logrus.InfoLevel
	}
	logrus.SetLevel(level)

	if cfg.LogFormat == "json" {
		logrus.SetFormatter(&logrus.JSONFormatter{})
	} else {
		logrus.SetFormatter(&logrus.TextFormatter{
			FullTimestamp: true,
		})
	}

	logrus.Info("Starting API Gateway...")
	logrus.WithFields(logrus.Fields{
		"auth_service":        cfg.AuthServiceURL,
		"client_service":      cfg.ClientServiceURL,
		"appointment_service": cfg.AppointmentServiceURL,
		"medical_service":     cfg.MedicalServiceURL,
		"billing_service":     cfg.BillingServiceURL,
	}).Info("Backend services configured")

	// Setup routes
	router := routes.SetupRoutes(cfg)

	// Start server
	address := fmt.Sprintf("%s:%s", cfg.ServerHost, cfg.ServerPort)
	logrus.Infof("API Gateway listening on %s", address)
	logrus.Info("Access the API at http://localhost:8080/api/v1")

	if err := router.Run(address); err != nil {
		logrus.WithError(err).Fatal("Failed to start API Gateway")
	}
}
