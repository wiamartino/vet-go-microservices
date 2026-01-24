package repositories

import (
	"time"

	"gorm.io/gorm"

	"billing-service/domain"
	"billing-service/infrastructure/database"
)

// InvoiceRepository implementation
type InvoiceRepository struct {
	db *database.DB
}

func NewInvoiceRepository(db *database.DB) *InvoiceRepository {
	return &InvoiceRepository{db: db}
}

func (r *InvoiceRepository) Create(invoice domain.Invoice) (domain.Invoice, error) {
	// Calculate balance before creating
	invoice.Balance = invoice.TotalAmount - invoice.PaidAmount

	if err := r.db.Create(&invoice).Error; err != nil {
		return domain.Invoice{}, err
	}
	return invoice, nil
}

func (r *InvoiceRepository) FindByID(id uint) (domain.Invoice, error) {
	var invoice domain.Invoice
	if err := r.db.Preload("Items").Preload("Payments").First(&invoice, id).Error; err != nil {
		return domain.Invoice{}, err
	}
	return invoice, nil
}

func (r *InvoiceRepository) FindAll(limit, offset int) ([]domain.Invoice, error) {
	var invoices []domain.Invoice
	query := r.db.Preload("Items").Preload("Payments").Order("created_at DESC")

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	if err := query.Find(&invoices).Error; err != nil {
		return nil, err
	}
	return invoices, nil
}

func (r *InvoiceRepository) FindByClientID(clientID uint) ([]domain.Invoice, error) {
	var invoices []domain.Invoice
	if err := r.db.Preload("Items").Preload("Payments").Where("client_id = ?", clientID).Order("created_at DESC").Find(&invoices).Error; err != nil {
		return nil, err
	}
	return invoices, nil
}

func (r *InvoiceRepository) FindByPetID(petID uint) ([]domain.Invoice, error) {
	var invoices []domain.Invoice
	if err := r.db.Preload("Items").Preload("Payments").Where("pet_id = ?", petID).Order("created_at DESC").Find(&invoices).Error; err != nil {
		return nil, err
	}
	return invoices, nil
}

func (r *InvoiceRepository) FindByStatus(status string) ([]domain.Invoice, error) {
	var invoices []domain.Invoice
	if err := r.db.Preload("Items").Preload("Payments").Where("status = ?", status).Order("created_at DESC").Find(&invoices).Error; err != nil {
		return nil, err
	}
	return invoices, nil
}

func (r *InvoiceRepository) FindOverdue() ([]domain.Invoice, error) {
	var invoices []domain.Invoice
	now := time.Now()
	if err := r.db.Preload("Items").Preload("Payments").
		Where("status IN ?", []string{"pending", "partial"}).
		Where("due_date < ?", now).
		Order("due_date ASC").
		Find(&invoices).Error; err != nil {
		return nil, err
	}
	return invoices, nil
}

func (r *InvoiceRepository) Update(invoice domain.Invoice) (domain.Invoice, error) {
	if err := r.db.Save(&invoice).Error; err != nil {
		return domain.Invoice{}, err
	}
	return r.FindByID(invoice.ID)
}

func (r *InvoiceRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Invoice{}, id).Error
}

func (r *InvoiceRepository) UpdateStatus(id uint, status string) error {
	return r.db.Model(&domain.Invoice{}).Where("id = ?", id).Update("status", status).Error
}

func (r *InvoiceRepository) CalculateBalance(id uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var invoice domain.Invoice
		if err := tx.Preload("Payments").First(&invoice, id).Error; err != nil {
			return err
		}

		paidAmount := 0.0
		for _, payment := range invoice.Payments {
			paidAmount += payment.Amount
		}

		balance := invoice.TotalAmount - paidAmount

		// Update status based on balance
		status := "pending"
		if balance <= 0 {
			status = "paid"
		} else if paidAmount > 0 {
			status = "partial"
		} else if time.Now().After(invoice.DueDate) {
			status = "overdue"
		}

		return tx.Model(&invoice).Updates(map[string]interface{}{
			"paid_amount": paidAmount,
			"balance":     balance,
			"status":      status,
		}).Error
	})
}

// PaymentRepository implementation
type PaymentRepository struct {
	db *database.DB
}

func NewPaymentRepository(db *database.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) Create(payment domain.Payment) (domain.Payment, error) {
	if err := r.db.Create(&payment).Error; err != nil {
		return domain.Payment{}, err
	}
	return payment, nil
}

func (r *PaymentRepository) FindByID(id uint) (domain.Payment, error) {
	var payment domain.Payment
	if err := r.db.Preload("Invoice").First(&payment, id).Error; err != nil {
		return domain.Payment{}, err
	}
	return payment, nil
}

func (r *PaymentRepository) FindAll(limit, offset int) ([]domain.Payment, error) {
	var payments []domain.Payment
	query := r.db.Preload("Invoice").Order("payment_date DESC")

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	if err := query.Find(&payments).Error; err != nil {
		return nil, err
	}
	return payments, nil
}

func (r *PaymentRepository) FindByInvoiceID(invoiceID uint) ([]domain.Payment, error) {
	var payments []domain.Payment
	if err := r.db.Where("invoice_id = ?", invoiceID).Order("payment_date DESC").Find(&payments).Error; err != nil {
		return nil, err
	}
	return payments, nil
}

func (r *PaymentRepository) Update(payment domain.Payment) (domain.Payment, error) {
	if err := r.db.Save(&payment).Error; err != nil {
		return domain.Payment{}, err
	}
	return r.FindByID(payment.ID)
}

func (r *PaymentRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Payment{}, id).Error
}
