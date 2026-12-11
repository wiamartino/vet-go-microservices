package database

import (
	"fmt"
	"go-vet/domain"
	"log"
	"os"
	"sync"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type DB struct {
	*gorm.DB
}

type AuditLog struct {
	ID        uint      `gorm:"primaryKey"`
	Method    string    `json:"method"`
	Path      string    `json:"path"`
	Timestamp time.Time `json:"timestamp"`
	Status    int       `json:"status"`
	User      string    `json:"user"`
}

var (
	dbInstance *DB
	mu         sync.RWMutex
)

// GetDB returns the current database instance
func GetDB() *DB {
	mu.RLock()
	defer mu.RUnlock()
	return dbInstance
}

// Models returns all database models that need to be migrated
func models() []interface{} {
	return []interface{}{
		&AuditLog{},
		&domain.User{},
		&domain.Client{},
		&domain.Veterinarian{},
		&domain.Pet{},
		&domain.Allergy{},
		&domain.Appointment{},
		&domain.Treatment{},
		&domain.Medication{},
		&domain.Invoice{},
		&domain.MedicalRecord{},
		&domain.Vaccination{},
		&domain.Surgery{},
	}
}

// getDSN builds the database connection string from environment variables
func getDSN() string {
	if err := godotenv.Load(".env"); err != nil {
		log.Printf("Warning: Error loading .env file: %v", err)
	}

	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_SSLMODE"),
		os.Getenv("DB_TIMEZONE"),
	)
}

// ConnectDatabase initializes the database connection
func ConnectDatabase() (*DB, error) {
	// Check if already connected
	mu.RLock()
	if dbInstance != nil {
		mu.RUnlock()
		return dbInstance, nil
	}
	mu.RUnlock()

	// Acquire write lock to initialize
	mu.Lock()
	defer mu.Unlock()

	// Double-check after acquiring write lock
	if dbInstance != nil {
		return dbInstance, nil
	}

	database, err := gorm.Open(postgres.Open(getDSN()), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := database.AutoMigrate(models()...); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	dbInstance = &DB{database}
	return dbInstance, nil
}

// DropAllTablesAndSeed drops all tables and reseeds the database
func DropAllTablesAndSeed() error {
	// Ensure database connection is initialized
	if dbInstance == nil {
		_, err := ConnectDatabase()
		if err != nil {
			return fmt.Errorf("failed to initialize database connection: %w", err)
		}
	}

	// Drop tables in reverse order (child tables first, then parent tables)
	// Drop each table individually to ensure proper foreign key constraint handling
	tablesToDrop := []interface{}{
		&domain.Surgery{},       // references Pet, Veterinarian
		&domain.Vaccination{},   // references Pet, Veterinarian
		&domain.MedicalRecord{}, // references Pet, Veterinarian, Appointment
		&domain.Invoice{},       // references Client, Appointment
		&domain.Medication{},    // independent
		&domain.Treatment{},     // independent
		&domain.Appointment{},   // references Pet, Veterinarian
		&domain.Allergy{},       // references Pet, Veterinarian
		&domain.Pet{},           // references Client
		&domain.Veterinarian{},  // independent
		&domain.Client{},        // independent
		&domain.User{},          // independent
		&AuditLog{},             // independent
	}

	for _, table := range tablesToDrop {
		if err := dbInstance.Migrator().DropTable(table); err != nil {
			log.Printf("Warning: failed to drop table %T: %v", table, err)
		}
	}

	// Recreate tables in correct order
	if err := dbInstance.AutoMigrate(models()...); err != nil {
		return fmt.Errorf("failed to recreate tables: %w", err)
	}

	// Seed database
	seedFile, err := os.ReadFile("database/seed.sql")
	if err != nil {
		return fmt.Errorf("failed to read seed file: %w", err)
	}

	// Run the seed inside a single transaction. A transaction pins one pooled
	// connection, so SET LOCAL (which lasts until COMMIT/ROLLBACK) is
	// guaranteed to apply to the seed statements. Running separate Exec calls
	// on the pool could put the SET and the seed on different connections.
	// Any failure rolls back the whole seed.
	return dbInstance.Transaction(func(tx *gorm.DB) error {
		// Disable foreign key triggers for this transaction only
		// (requires superuser or replication privileges).
		if err := tx.Exec("SET LOCAL session_replication_role = 'replica';").Error; err != nil {
			return fmt.Errorf("failed to disable foreign key checks: %w", err)
		}
		if err := tx.Exec(string(seedFile)).Error; err != nil {
			return fmt.Errorf("failed to execute seed file: %w", err)
		}
		return nil
	})
}
