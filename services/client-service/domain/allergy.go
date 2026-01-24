package domain

import "time"

// AllergySeverity represents the severity level of an allergy
type AllergySeverity string

const (
	AllergySeverityMild     AllergySeverity = "mild"
	AllergySeverityModerate AllergySeverity = "moderate"
	AllergySeveritySevere   AllergySeverity = "severe"
	AllergySeverityFatal    AllergySeverity = "fatal"
)

// AllergyType represents the type of allergy
type AllergyType string

const (
	AllergyTypeFood        AllergyType = "food"
	AllergyTypeMedication  AllergyType = "medication"
	AllergyTypeEnvironment AllergyType = "environment"
	AllergyTypeInsect      AllergyType = "insect"
	AllergyTypeOther       AllergyType = "other"
)

// Allergy represents a pet allergy
type Allergy struct {
	AllergyID     uint            `gorm:"primaryKey" json:"allergy_id"`
	PetID         uint            `json:"pet_id" binding:"required"`
	Allergen      string          `json:"allergen" binding:"required"`
	AllergyType   AllergyType     `json:"allergy_type" binding:"required"`
	Severity      AllergySeverity `json:"severity" binding:"required"`
	Reaction      string          `json:"reaction"`
	DiagnosedDate time.Time       `json:"diagnosed_date"`
	DiagnosedBy   *uint           `json:"diagnosed_by,omitempty"`
	Notes         string          `json:"notes,omitempty"`
	IsActive      bool            `json:"is_active" gorm:"default:true"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

// AllergyRepository defines the interface for allergy data access
type AllergyRepository interface {
	FindAll() ([]Allergy, error)
	FindByID(id uint) (Allergy, error)
	FindByPetID(petID uint) ([]Allergy, error)
	FindActiveByPetID(petID uint) ([]Allergy, error)
	Create(allergy *Allergy) error
	Update(allergy *Allergy) error
	Delete(id uint) error
}
