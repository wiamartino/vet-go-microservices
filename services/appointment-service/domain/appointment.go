package domain

import "time"

// AppointmentStatus represents the status of an appointment
type AppointmentStatus string

const (
	StatusScheduled  AppointmentStatus = "scheduled"
	StatusConfirmed  AppointmentStatus = "confirmed"
	StatusInProgress AppointmentStatus = "in_progress"
	StatusCompleted  AppointmentStatus = "completed"
	StatusCancelled  AppointmentStatus = "cancelled"
	StatusNoShow     AppointmentStatus = "no_show"
)

// Appointment represents a veterinary appointment
type Appointment struct {
	ID              uint              `gorm:"primaryKey" json:"id"`
	PetID           uint              `gorm:"not null;index" json:"pet_id" binding:"required"`
	ClientID        uint              `gorm:"not null;index" json:"client_id" binding:"required"`
	VeterinarianID  uint              `gorm:"not null;index" json:"veterinarian_id" binding:"required"`
	AppointmentDate time.Time         `gorm:"not null;index" json:"appointment_date" binding:"required"`
	Duration        int               `gorm:"default:30" json:"duration" binding:"omitempty,min=15,max=480"` // in minutes
	Status          AppointmentStatus `gorm:"type:varchar(20);default:'scheduled'" json:"status" binding:"omitempty,oneof=scheduled confirmed in_progress completed cancelled no_show"`
	Reason          string            `gorm:"type:text" json:"reason" binding:"required,min=5"`
	Notes           string            `gorm:"type:text" json:"notes"`
	CreatedAt       time.Time         `json:"created_at,omitempty"`
	UpdatedAt       time.Time         `json:"updated_at,omitempty"`

	// Loaded for responses, never taken from request bodies: binding:"-"
	// stops request validation from requiring a full nested veterinarian
	// (whose fields are required) on every appointment request.
	Veterinarian Veterinarian `gorm:"foreignKey:VeterinarianID" json:"veterinarian,omitempty" binding:"-"`
}

// ValidStatuses lists every AppointmentStatus.
var ValidStatuses = map[AppointmentStatus]bool{
	StatusScheduled:  true,
	StatusConfirmed:  true,
	StatusInProgress: true,
	StatusCompleted:  true,
	StatusCancelled:  true,
	StatusNoShow:     true,
}

// IsFinal reports whether an appointment in this status is over and can no
// longer be changed.
func (s AppointmentStatus) IsFinal() bool {
	return s == StatusCompleted || s == StatusCancelled || s == StatusNoShow
}

// AppointmentRepository defines methods for appointment data access
type AppointmentRepository interface {
	FindAll() ([]Appointment, error)
	FindByID(id uint) (Appointment, error)
	FindByPetID(petID uint) ([]Appointment, error)
	FindByClientID(clientID uint) ([]Appointment, error)
	FindByVeterinarianID(vetID uint) ([]Appointment, error)
	FindByDateRange(start, end time.Time) ([]Appointment, error)
	FindByStatus(status AppointmentStatus) ([]Appointment, error)
	Create(appointment *Appointment) error
	Update(appointment *Appointment) error
	Delete(id uint) error
	DeleteByPetID(petID uint) (int64, error)
}
