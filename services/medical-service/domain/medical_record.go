package domain

import "time"

// MedicalRecord represents a medical record for a pet
type MedicalRecord struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	PetID           uint      `gorm:"not null;index" json:"pet_id" binding:"required"`
	AppointmentID   uint      `gorm:"index" json:"appointment_id" binding:"omitempty"`
	Date            time.Time `gorm:"not null" json:"date" binding:"required"`
	ChiefComplaint  string    `gorm:"type:text" json:"chief_complaint" binding:"required"`
	Diagnosis       string    `gorm:"type:text" json:"diagnosis"`
	Notes           string    `gorm:"type:text" json:"notes"`
	Weight          float64   `json:"weight" binding:"omitempty,min=0"`           // in kg
	Temperature     float64   `json:"temperature" binding:"omitempty,min=0"`      // in celsius
	HeartRate       int       `json:"heart_rate" binding:"omitempty,min=0"`       // beats per minute
	RespiratoryRate int       `json:"respiratory_rate" binding:"omitempty,min=0"` // breaths per minute
	CreatedAt       time.Time `json:"created_at,omitempty"`
	UpdatedAt       time.Time `json:"updated_at,omitempty"`

	// Relationships
	Treatments   []Treatment   `gorm:"foreignKey:MedicalRecordID" json:"treatments,omitempty"`
	Medications  []Medication  `gorm:"foreignKey:MedicalRecordID" json:"medications,omitempty"`
	Vaccinations []Vaccination `gorm:"foreignKey:MedicalRecordID" json:"vaccinations,omitempty"`
	Surgeries    []Surgery     `gorm:"foreignKey:MedicalRecordID" json:"surgeries,omitempty"`
}

// MedicalRecordRepository defines methods for medical record data access
type MedicalRecordRepository interface {
	FindAll() ([]MedicalRecord, error)
	FindByID(id uint) (MedicalRecord, error)
	FindByPetID(petID uint) ([]MedicalRecord, error)
	Create(record *MedicalRecord) error
	Update(record *MedicalRecord) error
	Exists(id uint) (bool, error)
	// Delete removes the record together with its treatments and
	// medications, and unlinks (but keeps) its vaccinations and surgeries.
	Delete(id uint) error
	// DeleteAllForPet removes everything held for a pet: its medical
	// records with their treatments and medications, its vaccinations and
	// its surgeries, in one transaction.
	DeleteAllForPet(petID uint) error
}
