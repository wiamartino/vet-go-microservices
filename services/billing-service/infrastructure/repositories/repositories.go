package repositories

import (
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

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
		return domain.Invoice{}, notFoundErr(err)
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

func (r *InvoiceRepository) ApplyUpdate(id uint, mutate domain.InvoiceMutator) (domain.Invoice, error) {
	err := r.db.Transaction(func(tx *gorm.DB) error {
		invoice, err := lockInvoice(tx, id)
		if err != nil {
			return err
		}
		if err := tx.Preload("Items").Preload("Payments").First(&invoice, id).Error; err != nil {
			return err
		}

		replaceItems, err := mutate(&invoice)
		if err != nil {
			return err
		}

		if replaceItems {
			if err := tx.Where("invoice_id = ?", id).Delete(&domain.InvoiceItem{}).Error; err != nil {
				return err
			}
			for i := range invoice.Items {
				invoice.Items[i].ID = 0
				invoice.Items[i].InvoiceID = id
			}
			if len(invoice.Items) > 0 {
				if err := tx.Create(&invoice.Items).Error; err != nil {
					return err
				}
			}
		}

		// Persist only the editable fields; derived ones are set by recalc.
		if err := tx.Model(&domain.Invoice{ID: id}).
			Select("due_date", "notes", "appointment_id", "total_amount").
			Updates(map[string]interface{}{
				"due_date":       invoice.DueDate,
				"notes":          invoice.Notes,
				"appointment_id": invoice.AppointmentID,
				"total_amount":   domain.RoundMoney(invoice.TotalAmount),
			}).Error; err != nil {
			return err
		}

		return recalculateInvoice(tx, id)
	})
	if err != nil {
		return domain.Invoice{}, err
	}
	return r.FindByID(id)
}

func (r *InvoiceRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Invoice{}, id).Error
}

// DeleteUnpaidByPetID implements domain.InvoiceRepository. Invoice items
// are removed by the ON DELETE CASCADE foreign key.
func (r *InvoiceRepository) DeleteUnpaidByPetID(petID uint) (deleted, kept int64, err error) {
	err = r.db.Transaction(func(tx *gorm.DB) error {
		hasPayments := tx.Model(&domain.Payment{}).Select("1").Where("payments.invoice_id = invoices.id")
		res := tx.Where("pet_id = ? AND NOT EXISTS (?)", petID, hasPayments).Delete(&domain.Invoice{})
		if res.Error != nil {
			return res.Error
		}
		deleted = res.RowsAffected
		return tx.Model(&domain.Invoice{}).Where("pet_id = ?", petID).Count(&kept).Error
	})
	return deleted, kept, err
}

func (r *InvoiceRepository) UpdateStatus(id uint, status string) error {
	return r.db.Model(&domain.Invoice{}).Where("id = ?", id).Update("status", status).Error
}

// lockInvoice loads the invoice row with SELECT ... FOR UPDATE, serializing
// concurrent changes to the same invoice until the transaction ends.
func lockInvoice(tx *gorm.DB, id uint) (domain.Invoice, error) {
	var invoice domain.Invoice
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&invoice, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Invoice{}, domain.ErrNotFound
	}
	return invoice, err
}

// sumPayments returns the total of an invoice's payments, optionally
// excluding one payment.
func sumPayments(tx *gorm.DB, invoiceID, excludePaymentID uint) (float64, error) {
	var total float64
	q := tx.Model(&domain.Payment{}).Where("invoice_id = ?", invoiceID)
	if excludePaymentID != 0 {
		q = q.Where("id <> ?", excludePaymentID)
	}
	err := q.Select("COALESCE(SUM(amount), 0)").Scan(&total).Error
	return domain.RoundMoney(total), err
}

// recalculateInvoice recomputes paid amount, balance and status from the
// invoice's payments. Must run inside the transaction that changed them.
// A cancelled invoice stays cancelled.
func recalculateInvoice(tx *gorm.DB, id uint) error {
	var invoice domain.Invoice
	if err := tx.First(&invoice, id).Error; err != nil {
		return err
	}

	paid, err := sumPayments(tx, id, 0)
	if err != nil {
		return err
	}
	total := domain.RoundMoney(invoice.TotalAmount)
	balance := domain.RoundMoney(total - paid)

	status := invoice.Status
	if status != "cancelled" {
		switch {
		case domain.ToCents(balance) <= 0:
			status = "paid"
		case domain.ToCents(paid) > 0:
			status = "partial"
		case time.Now().After(invoice.DueDate):
			status = "overdue"
		default:
			status = "pending"
		}
	}

	return tx.Model(&domain.Invoice{ID: id}).Updates(map[string]interface{}{
		"paid_amount": paid,
		"balance":     balance,
		"status":      status,
	}).Error
}

// PaymentRepository implementation
type PaymentRepository struct {
	db *database.DB
}

func NewPaymentRepository(db *database.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) CreateChecked(payment domain.Payment, guard domain.PaymentGuard) (domain.Payment, error) {
	err := r.db.Transaction(func(tx *gorm.DB) error {
		invoice, err := lockInvoice(tx, payment.InvoiceID)
		if err != nil {
			return err
		}
		paid, err := sumPayments(tx, payment.InvoiceID, 0)
		if err != nil {
			return err
		}
		if err := guard(invoice, paid); err != nil {
			return err
		}
		if err := tx.Omit("Invoice").Create(&payment).Error; err != nil {
			return err
		}
		return recalculateInvoice(tx, payment.InvoiceID)
	})
	if err != nil {
		return domain.Payment{}, err
	}
	return payment, nil
}

func (r *PaymentRepository) UpdateChecked(payment domain.Payment, guard domain.PaymentGuard) (domain.Payment, error) {
	err := r.db.Transaction(func(tx *gorm.DB) error {
		invoice, err := lockInvoice(tx, payment.InvoiceID)
		if err != nil {
			return err
		}
		paidByOthers, err := sumPayments(tx, payment.InvoiceID, payment.ID)
		if err != nil {
			return err
		}
		if err := guard(invoice, paidByOthers); err != nil {
			return err
		}
		if err := tx.Model(&domain.Payment{ID: payment.ID}).
			Select("payment_date", "amount", "payment_method", "transaction_id", "notes").
			Updates(map[string]interface{}{
				"payment_date":   payment.PaymentDate,
				"amount":         payment.Amount,
				"payment_method": payment.PaymentMethod,
				"transaction_id": payment.TransactionID,
				"notes":          payment.Notes,
			}).Error; err != nil {
			return err
		}
		return recalculateInvoice(tx, payment.InvoiceID)
	})
	if err != nil {
		return domain.Payment{}, err
	}
	return r.FindByID(payment.ID)
}

func (r *PaymentRepository) FindByID(id uint) (domain.Payment, error) {
	var payment domain.Payment
	if err := r.db.Preload("Invoice").First(&payment, id).Error; err != nil {
		return domain.Payment{}, notFoundErr(err)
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

// Delete removes a payment and recalculates its invoice in one transaction.
func (r *PaymentRepository) Delete(id uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var payment domain.Payment
		err := tx.First(&payment, id).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		if _, err := lockInvoice(tx, payment.InvoiceID); err != nil {
			return err
		}
		if err := tx.Delete(&domain.Payment{}, id).Error; err != nil {
			return err
		}
		return recalculateInvoice(tx, payment.InvoiceID)
	})
}

// notFoundErr maps GORM's record-not-found to domain.ErrNotFound.
func notFoundErr(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.ErrNotFound
	}
	return err
}
