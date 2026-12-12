package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"

	"billing-service/application"
	"billing-service/controllers"
	"billing-service/infrastructure/database"
	"billing-service/infrastructure/repositories"
	"billing-service/routes"
	"github.com/vet-go/shared/events"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		logrus.Warn("No .env file found, using environment variables")
	}

	// Configure logging
	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "info"
	}
	level, err := logrus.ParseLevel(logLevel)
	if err != nil {
		level = logrus.InfoLevel
	}
	logrus.SetLevel(level)

	logFormat := os.Getenv("LOG_FORMAT")
	if logFormat == "json" {
		logrus.SetFormatter(&logrus.JSONFormatter{})
	} else {
		logrus.SetFormatter(&logrus.TextFormatter{
			FullTimestamp: true,
		})
	}

	logrus.Info("Starting Billing Service...")

	// Initialize database
	db, err := database.NewDatabase()
	if err != nil {
		logrus.WithError(err).Fatal("Failed to connect to database")
	}
	defer db.Close()

	// Run migrations
	if err := db.AutoMigrate(); err != nil {
		logrus.WithError(err).Fatal("Failed to run migrations")
	}

	// Initialize repositories
	invoiceRepo := repositories.NewInvoiceRepository(db)
	paymentRepo := repositories.NewPaymentRepository(db)

	// Initialize services
	clientServiceURL := os.Getenv("CLIENT_SERVICE_URL")
	if clientServiceURL == "" {
		clientServiceURL = "http://localhost:8082"
	}

	appointmentServiceURL := os.Getenv("APPOINTMENT_SERVICE_URL")
	if appointmentServiceURL == "" {
		appointmentServiceURL = "http://localhost:8083"
	}

	medicalServiceURL := os.Getenv("MEDICAL_SERVICE_URL")
	if medicalServiceURL == "" {
		medicalServiceURL = "http://localhost:8084"
	}

	invoiceService := application.NewInvoiceService(invoiceRepo, paymentRepo, clientServiceURL, appointmentServiceURL, medicalServiceURL)
	paymentService := application.NewPaymentService(paymentRepo, invoiceRepo)

	// Initialize controllers
	invoiceCtrl := controllers.NewInvoiceController(invoiceService)
	paymentCtrl := controllers.NewPaymentController(paymentService)

	// Setup routes
	router := routes.SetupRoutes(invoiceCtrl, paymentCtrl, map[string]events.HandlerFunc{
		events.PetDeleted: invoiceService.HandlePetDeleted,
	})

	// Start server
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8085"
	}

	host := os.Getenv("SERVER_HOST")
	if host == "" {
		host = "0.0.0.0"
	}

	address := fmt.Sprintf("%s:%s", host, port)
	logrus.Infof("Billing Service listening on %s", address)

	if err := router.Run(address); err != nil {
		logrus.WithError(err).Fatal("Failed to start server")
	}
}
