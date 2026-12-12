package main

import (
	"os"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	"github.com/vet-go/auth-service/application"
	"github.com/vet-go/auth-service/controllers"
	"github.com/vet-go/auth-service/infrastructure/database"
	"github.com/vet-go/auth-service/infrastructure/repositories"
	"github.com/vet-go/auth-service/routes"
	"github.com/vet-go/shared/logging"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		logrus.Warning("Error loading .env file")
	}

	// Setup logging
	logging.SetupLogging()

	logrus.Info("Starting Auth Service...")

	// Initialize database
	db, err := database.ConnectDatabase()
	if err != nil {
		logrus.WithError(err).Fatal("Failed to connect to database")
	}

	// Initialize repositories
	userRepo := repositories.NewUserRepository(db)

	// Initialize services
	userService := application.NewUserService(userRepo)

	// First admin account, from the environment (see .env.example).
	if err := userService.EnsureAdmin(os.Getenv("ADMIN_EMAIL"), os.Getenv("ADMIN_PASSWORD"), os.Getenv("ADMIN_NAME")); err != nil {
		logrus.WithError(err).Fatal("Failed to create the admin account from ADMIN_EMAIL / ADMIN_PASSWORD")
	}

	// Initialize controllers
	authController := controllers.NewAuthController(userService)

	// Setup router
	r := routes.SetupRouter(authController)

	// Get port from environment or use default
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8081"
	}

	logrus.WithField("port", port).Info("Auth Service is running")
	if err := r.Run(":" + port); err != nil {
		logrus.WithError(err).Fatal("Failed to start server")
	}
}
