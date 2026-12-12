package domain

import "time"

// SurgeryType represents the type of surgery
type SurgeryType string

const (
	SurgeryTypeSpayNeuter SurgeryType = "spay_neuter"
	SurgeryTypeDental     SurgeryType = "dental"
	SurgeryTypeOrthopedic SurgeryType = "orthopedic"
	SurgeryTypeSoftTissue SurgeryType = "soft_tissue"
	SurgeryTypeEmergency  SurgeryType = "emergency"
	SurgeryTypeOther      SurgeryType = "other"
)

// ValidSurgeryTypes lists every accepted SurgeryType.
var ValidSurgeryTypes = map[SurgeryType]bool{
	SurgeryTypeSpayNeuter: true,
	SurgeryTypeDental:     true,
	SurgeryTypeOrthopedic: true,
	SurgeryTypeSoftTissue: true,
	SurgeryTypeEmergency:  true,
	SurgeryTypeOther:      true,
}

// SurgeryStatus is the lifecycle state of a surgery.
type SurgeryStatus string

const (
	SurgeryStatusScheduled  SurgeryStatus = "scheduled"
	SurgeryStatusInProgress SurgeryStatus = "in_progress"
	SurgeryStatusCompleted  SurgeryStatus = "completed"
	SurgeryStatusCancelled  SurgeryStatus = "cancelled"
)

// ValidSurgeryStatuses lists every SurgeryStatus.
var ValidSurgeryStatuses = map[SurgeryStatus]bool{
	SurgeryStatusScheduled:  true,
	SurgeryStatusInProgress: true,
	SurgeryStatusCompleted:  true,
	SurgeryStatusCancelled:  true,
}

// Surgery is a surgical procedure scheduled for, or performed on, a pet.
// SurgeryDate is when it is scheduled; ActualDate is set on completion.
type Surgery struct {
	ID               uint          `gorm:"primaryKey" json:"id"`
	PetID            uint          `gorm:"index" json:"pet_id" binding:"required"`
	VeterinarianID   uint          `gorm:"index" json:"veterinarian_id" binding:"required"`
	MedicalRecordID  *uint         `gorm:"index" json:"medical_record_id,omitempty"`
	Name             string        `gorm:"size:200;not null" json:"name" binding:"required,min=2,max=200"`
	Type             SurgeryType   `gorm:"type:varchar(50)" json:"type"`
	Status           SurgeryStatus `gorm:"type:varchar(20);not null;default:'scheduled';index" json:"status"`
	Description      string        `gorm:"type:text" json:"description"`
	SurgeryDate      time.Time     `gorm:"not null;index" json:"surgery_date" binding:"required"`
	ActualDate       *time.Time    `json:"actual_date,omitempty"`
	Duration         int           `json:"duration" binding:"omitempty,min=0"` // in minutes
	Surgeon          string        `gorm:"size:200" json:"surgeon"`            // Veterinarian name
	Anesthesia       string        `gorm:"size:200" json:"anesthesia"`
	PreOpNotes       string        `gorm:"type:text" json:"pre_op_notes"`
	Complications    string        `gorm:"type:text" json:"complications"`
	PostOpCare       string        `gorm:"type:text" json:"post_op_care"`
	FollowUpRequired bool          `json:"follow_up_required"`
	FollowUpDate     *time.Time    `json:"follow_up_date,omitempty"`
	Cost             float64       `json:"cost" binding:"omitempty,min=0"`
	CreatedAt        time.Time     `json:"created_at,omitempty"`
	UpdatedAt        time.Time     `json:"updated_at,omitempty"`
}

// SurgeryRepository defines methods for surgery data access
type SurgeryRepository interface {
	FindAll() ([]Surgery, error)
	FindByID(id uint) (Surgery, error)
	FindByPetID(petID uint) ([]Surgery, error)
	FindByStatus(status SurgeryStatus) ([]Surgery, error)
	// FindScheduledBetween returns surgeries with from <= SurgeryDate < to.
	FindScheduledBetween(from, to time.Time) ([]Surgery, error)
	Create(surgery *Surgery) error
	Update(surgery *Surgery) error
	Delete(id uint) error
}
