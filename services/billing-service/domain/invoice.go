package domain

import "time"

type Invoice struct {
	ID            uint          `gorm:"primaryKey" json:"id"`
	InvoiceNumber string        `gorm:"uniqueIndex;size:50" json:"invoice_number" binding:"omitempty,max=50"` // generated when empty
	ClientID      uint          `json:"client_id" binding:"required"`
	PetID         uint          `json:"pet_id" binding:"required"`
	AppointmentID *uint         `json:"appointment_id,omitempty"`
	IssueDate     time.Time     `json:"issue_date" binding:"required"`
	DueDate       time.Time     `json:"due_date" binding:"required"`
	TotalAmount   float64       `json:"total_amount" binding:"required,min=0"`
	PaidAmount    float64       `gorm:"default:0" json:"paid_amount"`
	Balance       float64       `json:"balance"`
	Status        string        `gorm:"default:'pending'" json:"status" binding:"omitempty,oneof=pending paid partial overdue cancelled"`
	Notes         string        `gorm:"type:text" json:"notes,omitempty"`
	Items         []InvoiceItem `gorm:"foreignKey:InvoiceID;constraint:OnDelete:CASCADE" json:"items,omitempty"`
	Payments      []Payment     `gorm:"foreignKey:InvoiceID;constraint:OnDelete:CASCADE" json:"payments,omitempty"`
	CreatedAt     time.Time     `json:"created_at,omitempty"`
	UpdatedAt     time.Time     `json:"updated_at,omitempty"`
}

type InvoiceItem struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	InvoiceID   uint      `json:"invoice_id" binding:"required"`
	Description string    `gorm:"size:255" json:"description" binding:"required"`
	ItemType    string    `json:"item_type" binding:"required,oneof=consultation treatment medication vaccination surgery other"`
	ReferenceID *uint     `json:"reference_id,omitempty"` // ID of the treatment, medication, etc.
	Quantity    int       `gorm:"default:1" json:"quantity" binding:"required,min=1"`
	UnitPrice   float64   `json:"unit_price" binding:"required,min=0"`
	Amount      float64   `json:"amount"` // Quantity * UnitPrice
	CreatedAt   time.Time `json:"created_at,omitempty"`
	UpdatedAt   time.Time `json:"updated_at,omitempty"`
}

type Payment struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	InvoiceID     uint      `json:"invoice_id" binding:"required"`
	Invoice       *Invoice  `gorm:"foreignKey:InvoiceID" json:"invoice,omitempty"`
	PaymentDate   time.Time `json:"payment_date" binding:"required"`
	Amount        float64   `json:"amount" binding:"required,min=0.01"`
	PaymentMethod string    `json:"payment_method" binding:"required,oneof=cash credit_card debit_card bank_transfer insurance check"`
	TransactionID string    `gorm:"size:100" json:"transaction_id,omitempty"`
	Notes         string    `gorm:"type:text" json:"notes,omitempty"`
	ProcessedBy   uint      `json:"processed_by,omitempty"` // User ID who processed the payment
	CreatedAt     time.Time `json:"created_at,omitempty"`
	UpdatedAt     time.Time `json:"updated_at,omitempty"`
}

// Repository interfaces
type InvoiceRepository interface {
	Create(invoice Invoice) (Invoice, error)
	FindByID(id uint) (Invoice, error)
	FindAll(limit, offset int) ([]Invoice, error)
	FindByClientID(clientID uint) ([]Invoice, error)
	FindByPetID(petID uint) ([]Invoice, error)
	FindByStatus(status string) ([]Invoice, error)
	FindOverdue() ([]Invoice, error)
	Update(invoice Invoice) (Invoice, error)
	Delete(id uint) error
	UpdateStatus(id uint, status string) error
	CalculateBalance(id uint) error
}

type PaymentRepository interface {
	Create(payment Payment) (Payment, error)
	FindByID(id uint) (Payment, error)
	FindAll(limit, offset int) ([]Payment, error)
	FindByInvoiceID(invoiceID uint) ([]Payment, error)
	Update(payment Payment) (Payment, error)
	Delete(id uint) error
}
