package domain

import (
	"time"
)

type Invoice struct {
	InvoiceID     uint      `gorm:"primaryKey" json:"invoice_id"`
	Date          time.Time `json:"date"`
	Total         float64   `json:"total"`
	ClientID      uint      `json:"client_id"`
	AppointmentID uint      `json:"appointment_id"`
	// Related records are loaded for responses, never taken from request
	// bodies: binding:"-" stops request validation from requiring a full
	// nested client (whose fields are required) on every invoice request.
	Client      Client      `binding:"-"`
	Appointment Appointment `binding:"-"`
}

type InvoiceRepository interface {
	FindAll() ([]Invoice, error)
	FindByID(id uint) (Invoice, error)
	Create(invoice *Invoice) error
	Update(invoice *Invoice) error
	Delete(id uint) error
}
