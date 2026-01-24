package domain

import "time"

// Veterinarian represents a veterinarian in the system
type Veterinarian struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	Name            string    `gorm:"size:100;not null" json:"name" binding:"required,min=2,max=100"`
	Email           string    `gorm:"uniqueIndex;size:255" json:"email" binding:"required,email"`
	Phone           string    `gorm:"size:20" json:"phone" binding:"omitempty,min=7,max=20"`
	Specialty       string    `gorm:"size:100" json:"specialty" binding:"omitempty,max=100"`
	LicenseNumber   string    `gorm:"uniqueIndex;size:50" json:"license_number" binding:"required,min=3,max=50"`
	IsActive        bool      `gorm:"default:true" json:"is_active"`
	YearsExperience int       `json:"years_experience" binding:"omitempty,min=0"`
	CreatedAt       time.Time `json:"created_at,omitempty"`
	UpdatedAt       time.Time `json:"updated_at,omitempty"`

	// Relationships
	Appointments []Appointment `gorm:"foreignKey:VeterinarianID" json:"appointments,omitempty"`
}

// VeterinarianRepository defines methods for veterinarian data access
type VeterinarianRepository interface {
	FindAll() ([]Veterinarian, error)
	FindByID(id uint) (Veterinarian, error)
	FindActive() ([]Veterinarian, error)
	FindBySpecialty(specialty string) ([]Veterinarian, error)
	Create(vet *Veterinarian) error
	Update(vet *Veterinarian) error
	Delete(id uint) error
}
