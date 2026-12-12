package database

import (
	"fmt"
	"os"

	"github.com/sirupsen/logrus"
	"github.com/vet-go/auth-service/domain"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// DB wraps gorm.DB
type DB struct {
	*gorm.DB
}

// ConnectDatabase establishes database connection
func ConnectDatabase() (*DB, error) {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_SSLMODE"),
		os.Getenv("DB_TIMEZONE"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	logrus.Info("Database connection established")

	// Auto migrate
	if err := db.AutoMigrate(&domain.User{}); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	// The self-registration role "user" became "receptionist".
	if err := db.Model(&domain.User{}).Where("role = ? OR role = ''", "user").Update("role", "receptionist").Error; err != nil {
		return nil, fmt.Errorf("failed to migrate user roles: %w", err)
	}

	logrus.Info("Database migration completed")

	return &DB{db}, nil
}
