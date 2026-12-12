package database

import (
	"fmt"
	"os"

	"github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/vet-go/medical-service/domain"
)

type DB = gorm.DB

// Connect establishes database connection
func Connect() (*DB, error) {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	logrus.Info("Database connection established")
	return db, nil
}

// Migrate runs database migrations
func Migrate(db *DB) error {
	err := db.AutoMigrate(
		&domain.MedicalRecord{},
		&domain.Treatment{},
		&domain.Medication{},
		&domain.Vaccination{},
		&domain.Surgery{},
	)
	if err != nil {
		return err
	}

	// AutoMigrate adds columns but never relaxes NOT NULL. Vaccinations and
	// surgeries used to require a medical record and an administration date;
	// both are optional now. DROP NOT NULL is a no-op when already nullable.
	for _, stmt := range []string{
		"ALTER TABLE vaccinations ALTER COLUMN medical_record_id DROP NOT NULL",
		"ALTER TABLE vaccinations ALTER COLUMN date_administered DROP NOT NULL",
		"ALTER TABLE surgeries ALTER COLUMN medical_record_id DROP NOT NULL",
	} {
		if err := db.Exec(stmt).Error; err != nil {
			return err
		}
	}

	logrus.Info("Database migrations completed")
	return nil
}
