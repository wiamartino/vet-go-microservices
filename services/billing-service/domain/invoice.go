package domain

import (
	"errors"
	"math"
	"time"
)

type Invoice struct {
	ID            uint          `gorm:"primaryKey" json:"id"`
	InvoiceNumber string        `gorm:"uniqueIndex;size:50" json:"invoice_number" binding:"omitempty,max=50"` // generated when empty
	ClientID      uint          `json:"client_id" binding:"required"`
	PetID         uint          `json:"pet_id" binding:"required"`
	AppointmentID *uint         `json:"appointment_id,omitempty"`
	IssueDate     time.Time     `json:"issue_date" binding:"required"`
	DueDate       time.Time     `json:"due_date" binding:"required"`
	TotalAmount   float64       `gorm:"type:numeric(12,2)" json:"total_amount"`          // computed from items
	PaidAmount    float64       `gorm:"type:numeric(12,2);default:0" json:"paid_amount"` // computed from payments
	Balance       float64       `gorm:"type:numeric(12,2)" json:"balance"`               // computed
	Status        string        `gorm:"default:'pending'" json:"status"`                 // derived; changed only via payments or cancel
	Notes         string        `gorm:"type:text" json:"notes,omitempty"`
	Items         []InvoiceItem `gorm:"foreignKey:InvoiceID;constraint:OnDelete:CASCADE" json:"items,omitempty" binding:"required,min=1,dive"`
	Payments      []Payment     `gorm:"foreignKey:InvoiceID;constraint:OnDelete:CASCADE" json:"payments,omitempty"`
	CreatedAt     time.Time     `json:"created_at,omitempty"`
	UpdatedAt     time.Time     `json:"updated_at,omitempty"`
}

type InvoiceItem struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	InvoiceID   uint      `json:"invoice_id"` // set from the parent invoice
	Description string    `gorm:"size:255" json:"description" binding:"required"`
	ItemType    string    `json:"item_type" binding:"required,oneof=consultation treatment medication vaccination surgery other"`
	ReferenceID *uint     `json:"reference_id,omitempty"` // ID of the treatment, medication, etc.
	Quantity    int       `gorm:"default:1" json:"quantity" binding:"required,min=1"`
	UnitPrice   float64   `gorm:"type:numeric(12,2)" json:"unit_price" binding:"min=0"`
	Amount      float64   `gorm:"type:numeric(12,2)" json:"amount"` // Quantity * UnitPrice, computed
	CreatedAt   time.Time `json:"created_at,omitempty"`
	UpdatedAt   time.Time `json:"updated_at,omitempty"`
}

type Payment struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	InvoiceID     uint      `json:"invoice_id" binding:"required"`
	Invoice       *Invoice  `gorm:"foreignKey:InvoiceID" json:"invoice,omitempty"`
	PaymentDate   time.Time `json:"payment_date" binding:"required"`
	Amount        float64   `gorm:"type:numeric(12,2)" json:"amount" binding:"required,min=0.01"`
	PaymentMethod string    `json:"payment_method" binding:"required,oneof=cash credit_card debit_card bank_transfer insurance check"`
	TransactionID string    `gorm:"size:100" json:"transaction_id,omitempty"`
	Notes         string    `gorm:"type:text" json:"notes,omitempty"`
	ProcessedBy   uint      `json:"processed_by,omitempty"` // User ID who processed the payment
	CreatedAt     time.Time `json:"created_at,omitempty"`
	UpdatedAt     time.Time `json:"updated_at,omitempty"`
}

// InvoiceUpdate holds the client-editable fields of an invoice. Nil fields
// are left unchanged. Amounts, paid amount, balance and status are always
// derived and can't be set directly; client and pet can't be reassigned.
type InvoiceUpdate struct {
	DueDate       *time.Time     `json:"due_date"`
	Notes         *string        `json:"notes"`
	AppointmentID *uint          `json:"appointment_id"`
	Items         *[]InvoiceItem `json:"items" binding:"omitempty,min=1,dive"`
}

// ErrNotFound is returned by repositories when a record does not exist.
var ErrNotFound = errors.New("record not found")

// InvoiceMutator applies changes to a locked invoice (Items and Payments
// loaded). It returns whether the invoice's items must be replaced.
type InvoiceMutator func(invoice *Invoice) (replaceItems bool, err error)

// PaymentGuard validates a payment change against the locked invoice.
// paidByOthers is the total of the invoice's other payments.
type PaymentGuard func(invoice Invoice, paidByOthers float64) error

// RoundMoney rounds an amount to whole cents.
func RoundMoney(v float64) float64 { return math.Round(v*100) / 100 }

// ToCents converts an amount to integer cents, for exact comparisons.
func ToCents(v float64) int64 { return int64(math.Round(v * 100)) }

// Repository interfaces
type InvoiceRepository interface {
	Create(invoice Invoice) (Invoice, error)
	FindByID(id uint) (Invoice, error)
	FindAll(limit, offset int) ([]Invoice, error)
	FindByClientID(clientID uint) ([]Invoice, error)
	FindByPetID(petID uint) ([]Invoice, error)
	FindByStatus(status string) ([]Invoice, error)
	FindOverdue() ([]Invoice, error)
	// ApplyUpdate locks the invoice, applies mutate, saves the editable
	// fields (and items, if requested) and recalculates totals, atomically.
	ApplyUpdate(id uint, mutate InvoiceMutator) (Invoice, error)
	Delete(id uint) error
	UpdateStatus(id uint, status string) error
	// DeleteUnpaidByPetID deletes the pet's invoices that have no payments
	// (their items go with them) and reports how many were deleted and how
	// many were kept because they have payments.
	DeleteUnpaidByPetID(petID uint) (deleted, kept int64, err error)
}

type PaymentRepository interface {
	FindByID(id uint) (Payment, error)
	FindAll(limit, offset int) ([]Payment, error)
	FindByInvoiceID(invoiceID uint) ([]Payment, error)
	// CreateChecked / UpdateChecked / Delete lock the payment's invoice, run
	// guard (create/update), write the payment and recalculate the invoice
	// balance in one transaction, so concurrent payments can't overpay.
	CreateChecked(payment Payment, guard PaymentGuard) (Payment, error)
	UpdateChecked(payment Payment, guard PaymentGuard) (Payment, error)
	Delete(id uint) error
}
