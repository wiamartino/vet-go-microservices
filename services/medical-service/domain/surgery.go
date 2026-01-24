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

// Surgery represents a surgical procedure performed on a pet
type Surgery struct {
	ID              uint        `gorm:"primaryKey" json:"id"`
	MedicalRecordID uint        `gorm:"not null;index" json:"medical_record_id" binding:"required"`
	Name            string      `gorm:"size:200;not null" json:"name" binding:"required,min=2,max=200"`
	Type            SurgeryType `gorm:"type:varchar(50)" json:"type" binding:"required"`
	Description     string      `gorm:"type:text" json:"description"`
	SurgeryDate     time.Time   `gorm:"not null" json:"surgery_date" binding:"required"`
	Duration        int         `json:"duration"`                // in minutes
	Surgeon         string      `gorm:"size:200" json:"surgeon"` // Veterinarian name
	Anesthesia      string      `gorm:"size:200" json:"anesthesia"`
	Complications   string      `gorm:"type:text" json:"complications"`
	PostOpCare      string      `gorm:"type:text" json:"post_op_care"`
	Cost            float64     `json:"cost" binding:"omitempty,min=0"`
	CreatedAt       time.Time   `json:"created_at,omitempty"`
	UpdatedAt       time.Time   `json:"updated_at,omitempty"`
}

// SurgeryRepository defines methods for surgery data access
type SurgeryRepository interface {
	FindAll() ([]Surgery, error)
	FindByID(id uint) (Surgery, error)
	FindByMedicalRecordID(recordID uint) ([]Surgery, error)
	FindByType(surgeryType SurgeryType) ([]Surgery, error)
	Create(surgery *Surgery) error
	Update(surgery *Surgery) error
	Delete(id uint) error
}
