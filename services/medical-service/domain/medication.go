package domain

import "time"

// Medication represents medication prescribed to a pet
type Medication struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	MedicalRecordID uint      `gorm:"not null;index" json:"medical_record_id" binding:"required"`
	Name            string    `gorm:"size:200;not null" json:"name" binding:"required,min=2,max=200"`
	Dosage          string    `gorm:"size:100" json:"dosage" binding:"required"`
	Frequency       string    `gorm:"size:100" json:"frequency" binding:"required"` // e.g., "twice daily"
	Route           string    `gorm:"size:50" json:"route"`                         // e.g., "oral", "topical", "injection"
	StartDate       time.Time `gorm:"not null" json:"start_date" binding:"required"`
	EndDate         time.Time `json:"end_date"`
	Instructions    string    `gorm:"type:text" json:"instructions"`
	Cost            float64   `json:"cost" binding:"omitempty,min=0"`
	CreatedAt       time.Time `json:"created_at,omitempty"`
	UpdatedAt       time.Time `json:"updated_at,omitempty"`
}

// MedicationRepository defines methods for medication data access
type MedicationRepository interface {
	FindAll() ([]Medication, error)
	FindByID(id uint) (Medication, error)
	FindByMedicalRecordID(recordID uint) ([]Medication, error)
	FindActive() ([]Medication, error)
	Create(medication *Medication) error
	Update(medication *Medication) error
	Delete(id uint) error
}
