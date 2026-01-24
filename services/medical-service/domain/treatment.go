package domain

import "time"

// Treatment represents a treatment given to a pet
type Treatment struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	MedicalRecordID uint      `gorm:"not null;index" json:"medical_record_id" binding:"required"`
	Name            string    `gorm:"size:200;not null" json:"name" binding:"required,min=2,max=200"`
	Description     string    `gorm:"type:text" json:"description"`
	Cost            float64   `json:"cost" binding:"omitempty,min=0"`
	Date            time.Time `gorm:"not null" json:"date" binding:"required"`
	Duration        int       `json:"duration"` // in days
	Notes           string    `gorm:"type:text" json:"notes"`
	CreatedAt       time.Time `json:"created_at,omitempty"`
	UpdatedAt       time.Time `json:"updated_at,omitempty"`
}

// TreatmentRepository defines methods for treatment data access
type TreatmentRepository interface {
	FindAll() ([]Treatment, error)
	FindByID(id uint) (Treatment, error)
	FindByMedicalRecordID(recordID uint) ([]Treatment, error)
	Create(treatment *Treatment) error
	Update(treatment *Treatment) error
	Delete(id uint) error
}
