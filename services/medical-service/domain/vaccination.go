package domain

import "time"

// VaccinationStatus is the lifecycle state of a vaccination.
type VaccinationStatus string

const (
	VaccinationStatusScheduled VaccinationStatus = "scheduled"
	VaccinationStatusCompleted VaccinationStatus = "completed"
	VaccinationStatusCancelled VaccinationStatus = "cancelled"
)

// Vaccination is a vaccination scheduled for, or given to, a pet. A
// scheduled vaccination is due on NextDueDate; completing it records who
// gave it and when.
type Vaccination struct {
	ID               uint              `gorm:"primaryKey" json:"id"`
	PetID            uint              `gorm:"index" json:"pet_id" binding:"required"`
	MedicalRecordID  *uint             `gorm:"index" json:"medical_record_id,omitempty"`
	VeterinarianID   *uint             `gorm:"index" json:"veterinarian_id,omitempty"`
	VaccineName      string            `gorm:"size:200;not null" json:"vaccine_name" binding:"required,min=2,max=200"`
	Manufacturer     string            `gorm:"size:200" json:"manufacturer"`
	LotNumber        string            `gorm:"size:100" json:"lot_number"`
	DateScheduled    *time.Time        `json:"date_scheduled,omitempty"`
	DateAdministered *time.Time        `json:"date_administered,omitempty"`
	NextDueDate      *time.Time        `gorm:"index" json:"next_due_date,omitempty"`
	AdministeredBy   string            `gorm:"size:200" json:"administered_by"`
	Status           VaccinationStatus `gorm:"type:varchar(20);not null;default:'scheduled';index" json:"status"`
	SideEffects      string            `gorm:"type:text" json:"side_effects"`
	Notes            string            `gorm:"type:text" json:"notes"`
	Cost             float64           `json:"cost" binding:"omitempty,min=0"`
	CreatedAt        time.Time         `json:"created_at,omitempty"`
	UpdatedAt        time.Time         `json:"updated_at,omitempty"`
}

// VaccinationRepository defines methods for vaccination data access
type VaccinationRepository interface {
	FindAll() ([]Vaccination, error)
	FindByID(id uint) (Vaccination, error)
	FindByPetID(petID uint) ([]Vaccination, error)
	// FindScheduledDueBefore returns scheduled vaccinations whose
	// NextDueDate is before t, soonest first.
	FindScheduledDueBefore(t time.Time) ([]Vaccination, error)
	Create(vaccination *Vaccination) error
	Update(vaccination *Vaccination) error
	Delete(id uint) error
}
