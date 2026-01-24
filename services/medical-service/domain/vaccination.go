package domain

import "time"

// Vaccination represents a vaccination given to a pet
type Vaccination struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	MedicalRecordID  uint      `gorm:"not null;index" json:"medical_record_id" binding:"required"`
	VaccineName      string    `gorm:"size:200;not null" json:"vaccine_name" binding:"required,min=2,max=200"`
	Manufacturer     string    `gorm:"size:200" json:"manufacturer"`
	LotNumber        string    `gorm:"size:100" json:"lot_number"`
	DateAdministered time.Time `gorm:"not null" json:"date_administered" binding:"required"`
	NextDueDate      time.Time `json:"next_due_date"`
	AdministeredBy   string    `gorm:"size:200" json:"administered_by"` // Veterinarian name
	Notes            string    `gorm:"type:text" json:"notes"`
	Cost             float64   `json:"cost" binding:"omitempty,min=0"`
	CreatedAt        time.Time `json:"created_at,omitempty"`
	UpdatedAt        time.Time `json:"updated_at,omitempty"`
}

// VaccinationRepository defines methods for vaccination data access
type VaccinationRepository interface {
	FindAll() ([]Vaccination, error)
	FindByID(id uint) (Vaccination, error)
	FindByMedicalRecordID(recordID uint) ([]Vaccination, error)
	FindUpcoming(daysAhead int) ([]Vaccination, error)
	Create(vaccination *Vaccination) error
	Update(vaccination *Vaccination) error
	Delete(id uint) error
}
