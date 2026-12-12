package domain

import (
	"encoding/json"
	"time"
)

// AllergySeverity represents the severity level of an allergy
type AllergySeverity string

const (
	AllergySeverityMild     AllergySeverity = "mild"
	AllergySeverityModerate AllergySeverity = "moderate"
	AllergySeveritySevere   AllergySeverity = "severe"
	AllergySeverityFatal    AllergySeverity = "fatal"
)

// ValidAllergySeverities lists every AllergySeverity.
var ValidAllergySeverities = map[AllergySeverity]bool{
	AllergySeverityMild:     true,
	AllergySeverityModerate: true,
	AllergySeveritySevere:   true,
	AllergySeverityFatal:    true,
}

// AllergyType represents the type of allergy
type AllergyType string

const (
	AllergyTypeFood        AllergyType = "food"
	AllergyTypeMedication  AllergyType = "medication"
	AllergyTypeEnvironment AllergyType = "environment"
	AllergyTypeInsect      AllergyType = "insect"
	AllergyTypeOther       AllergyType = "other"
)

// ValidAllergyTypes lists every AllergyType.
var ValidAllergyTypes = map[AllergyType]bool{
	AllergyTypeFood:        true,
	AllergyTypeMedication:  true,
	AllergyTypeEnvironment: true,
	AllergyTypeInsect:      true,
	AllergyTypeOther:       true,
}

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
	IsActive      bool            `json:"is_active" gorm:"not null"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

// AllergyRepository defines the interface for allergy data access
type AllergyRepository interface {
	FindAll() ([]Allergy, error)
	FindByID(id uint) (Allergy, error)
	FindByPetID(petID uint) ([]Allergy, error)
	FindActiveByPetID(petID uint) ([]Allergy, error)
	FindBySeverity(severity AllergySeverity) ([]Allergy, error)
	Create(allergy *Allergy) error
	Update(allergy *Allergy) error
	Delete(id uint) error
}

// UnmarshalJSON decodes a Allergy, treating an omitted "is_active" as true:
// a newly reported allergy is active unless the caller explicitly says otherwise. An explicit false
// is preserved. (There is deliberately no GORM default on IsActive: with one,
// GORM treats an explicit false as "unset" and inserts true instead.)
func (a *Allergy) UnmarshalJSON(data []byte) error {
	type alias Allergy // alias has no methods, avoiding recursion
	aux := struct {
		*alias
		IsActive *bool `json:"is_active"`
	}{alias: (*alias)(a)}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	a.IsActive = aux.IsActive == nil || *aux.IsActive
	return nil
}
