package application

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/sirupsen/logrus"

	"billing-service/domain"
	"github.com/vet-go/shared/events"
)

// InvoiceService handles invoice business logic
type InvoiceService struct {
	repo                  domain.InvoiceRepository
	paymentRepo           domain.PaymentRepository
	clientServiceURL      string
	appointmentServiceURL string
	medicalServiceURL     string
}

func NewInvoiceService(repo domain.InvoiceRepository, paymentRepo domain.PaymentRepository, clientServiceURL, appointmentServiceURL, medicalServiceURL string) *InvoiceService {
	return &InvoiceService{
		repo:                  repo,
		paymentRepo:           paymentRepo,
		clientServiceURL:      clientServiceURL,
		appointmentServiceURL: appointmentServiceURL,
		medicalServiceURL:     medicalServiceURL,
	}
}

// CreateInvoice creates an invoice after validating the client and pet with
// the client service. authHeader is the caller's Authorization header; it is
// forwarded because the client service's endpoints require authentication.
func (s *InvoiceService) CreateInvoice(invoice domain.Invoice, authHeader string) (domain.Invoice, error) {
	// Validate client exists
	if err := s.validateClient(invoice.ClientID, authHeader); err != nil {
		return domain.Invoice{}, err
	}

	// Validate pet exists and belongs to client
	if err := s.validatePet(invoice.PetID, invoice.ClientID, authHeader); err != nil {
		return domain.Invoice{}, err
	}

	// Generate invoice number if not provided
	if invoice.InvoiceNumber == "" {
		invoice.InvoiceNumber = s.generateInvoiceNumber()
	}

	if !invoice.DueDate.IsZero() && !invoice.IssueDate.IsZero() && invoice.DueDate.Before(invoice.IssueDate) {
		return domain.Invoice{}, badRequest("due date must not be before issue date")
	}

	// Totals are always computed server-side; client-sent values are ignored.
	invoice.TotalAmount = priceItems(invoice.Items)
	invoice.PaidAmount = 0
	invoice.Balance = invoice.TotalAmount
	invoice.Status = "pending"

	// Set issue date if not provided
	if invoice.IssueDate.IsZero() {
		invoice.IssueDate = time.Now()
	}

	return s.repo.Create(invoice)
}

// priceItems sets each item's amount (rounded to cents) and returns the total.
func priceItems(items []domain.InvoiceItem) float64 {
	var totalCents int64
	for i := range items {
		items[i].UnitPrice = domain.RoundMoney(items[i].UnitPrice)
		items[i].Amount = domain.RoundMoney(float64(items[i].Quantity) * items[i].UnitPrice)
		totalCents += domain.ToCents(items[i].Amount)
	}
	return float64(totalCents) / 100
}

func (s *InvoiceService) GetInvoice(id uint) (domain.Invoice, error) {
	invoice, err := s.repo.FindByID(id)
	return invoice, mapNotFound(err, "invoice")
}

func (s *InvoiceService) GetAllInvoices(limit, offset int) ([]domain.Invoice, error) {
	return s.repo.FindAll(limit, offset)
}

func (s *InvoiceService) GetInvoicesByClient(clientID uint) ([]domain.Invoice, error) {
	return s.repo.FindByClientID(clientID)
}

func (s *InvoiceService) GetInvoicesByPet(petID uint) ([]domain.Invoice, error) {
	return s.repo.FindByPetID(petID)
}

func (s *InvoiceService) GetInvoicesByStatus(status string) ([]domain.Invoice, error) {
	return s.repo.FindByStatus(status)
}

func (s *InvoiceService) GetOverdueInvoices() ([]domain.Invoice, error) {
	return s.repo.FindOverdue()
}

// UpdateInvoice applies the editable fields in update. Status, paid amount
// and balance are never taken from the caller; they are recomputed.
func (s *InvoiceService) UpdateInvoice(id uint, update domain.InvoiceUpdate) (domain.Invoice, error) {
	invoice, err := s.repo.ApplyUpdate(id, func(inv *domain.Invoice) (bool, error) {
		if inv.Status == "paid" || inv.Status == "cancelled" {
			return false, conflict("cannot update paid or cancelled invoices")
		}

		if update.DueDate != nil {
			if update.DueDate.Before(inv.IssueDate) {
				return false, badRequest("due date must not be before issue date")
			}
			inv.DueDate = *update.DueDate
		}
		if update.Notes != nil {
			inv.Notes = *update.Notes
		}
		if update.AppointmentID != nil {
			inv.AppointmentID = update.AppointmentID
		}

		if update.Items == nil {
			return false, nil
		}
		items := *update.Items
		total := priceItems(items)
		if domain.ToCents(total) < domain.ToCents(inv.PaidAmount) {
			return false, conflict("new invoice total is less than the amount already paid")
		}
		inv.Items = items
		inv.TotalAmount = total
		return true, nil
	})
	return invoice, mapNotFound(err, "invoice")
}

func (s *InvoiceService) DeleteInvoice(id uint) error {
	invoice, err := s.repo.FindByID(id)
	if err != nil {
		return mapNotFound(err, "invoice")
	}

	// Deleting would cascade-delete payment records; cancel instead.
	if invoice.Status == "paid" || len(invoice.Payments) > 0 {
		return conflict("cannot delete an invoice that has payments")
	}

	return s.repo.Delete(id)
}

// CancelInvoice marks an invoice cancelled and returns it.
func (s *InvoiceService) CancelInvoice(id uint) (domain.Invoice, error) {
	invoice, err := s.repo.FindByID(id)
	if err != nil {
		return domain.Invoice{}, mapNotFound(err, "invoice")
	}

	if invoice.Status == "paid" {
		return domain.Invoice{}, conflict("cannot cancel paid invoices")
	}

	if err := s.repo.UpdateStatus(id, "cancelled"); err != nil {
		return domain.Invoice{}, err
	}
	return s.GetInvoice(id)
}

func (s *InvoiceService) generateInvoiceNumber() string {
	return fmt.Sprintf("INV-%d-%d", time.Now().Unix(), time.Now().Nanosecond())
}

// serviceHTTPClient is used for calls to other services; unlike
// http.DefaultClient it has a timeout so a slow dependency can't hang requests.
var serviceHTTPClient = &http.Client{Timeout: 10 * time.Second}

// getFromClientService performs an authenticated GET against the client service.
func (s *InvoiceService) getFromClientService(url, authHeader string) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	return serviceHTTPClient.Do(req)
}

func (s *InvoiceService) validateClient(clientID uint, authHeader string) error {
	url := fmt.Sprintf("%s/api/v1/clients/%d", s.clientServiceURL, clientID)
	resp, err := s.getFromClientService(url, authHeader)
	if err != nil {
		logrus.WithError(err).Error("Failed to validate client")
		return badGateway("failed to validate client with client service")
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusNotFound:
		return badRequest("client not found")
	case resp.StatusCode != http.StatusOK:
		logrus.WithField("status", resp.StatusCode).Error("Unexpected client service response validating client")
		return badGateway("failed to validate client with client service")
	}

	return nil
}

func (s *InvoiceService) validatePet(petID, clientID uint, authHeader string) error {
	url := fmt.Sprintf("%s/api/v1/pets/%d", s.clientServiceURL, petID)
	resp, err := s.getFromClientService(url, authHeader)
	if err != nil {
		logrus.WithError(err).Error("Failed to validate pet")
		return badGateway("failed to validate pet with client service")
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusNotFound:
		return badRequest("pet not found")
	case resp.StatusCode != http.StatusOK:
		logrus.WithField("status", resp.StatusCode).Error("Unexpected client service response validating pet")
		return badGateway("failed to validate pet with client service")
	}

	// Parse response to check if pet belongs to client
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return errors.New("failed to read pet response")
	}

	var result struct {
		Data struct {
			ClientID uint `json:"client_id"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return errors.New("failed to parse pet response")
	}

	if result.Data.ClientID != clientID {
		return badRequest("pet does not belong to the specified client")
	}

	return nil
}

// PaymentService handles payment business logic
type PaymentService struct {
	repo        domain.PaymentRepository
	invoiceRepo domain.InvoiceRepository
}

func NewPaymentService(repo domain.PaymentRepository, invoiceRepo domain.InvoiceRepository) *PaymentService {
	return &PaymentService{
		repo:        repo,
		invoiceRepo: invoiceRepo,
	}
}

// paymentGuard enforces the rules for adding or changing a payment of
// amount: the invoice must not be cancelled and must not be overpaid.
// It runs while the invoice row is locked.
func paymentGuard(amount float64) domain.PaymentGuard {
	return func(invoice domain.Invoice, paidByOthers float64) error {
		if invoice.Status == "cancelled" {
			return conflict("cannot pay cancelled invoices")
		}
		remaining := domain.ToCents(invoice.TotalAmount) - domain.ToCents(paidByOthers)
		if domain.ToCents(amount) > remaining {
			return badRequest(fmt.Sprintf("payment amount (%.2f) exceeds invoice balance (%.2f)",
				amount, float64(remaining)/100))
		}
		return nil
	}
}

func (s *PaymentService) CreatePayment(payment domain.Payment) (domain.Payment, error) {
	payment.ID = 0
	payment.Amount = domain.RoundMoney(payment.Amount)
	if payment.PaymentDate.IsZero() {
		payment.PaymentDate = time.Now()
	}

	created, err := s.repo.CreateChecked(payment, paymentGuard(payment.Amount))
	return created, mapNotFound(err, "invoice")
}

func (s *PaymentService) GetPayment(id uint) (domain.Payment, error) {
	payment, err := s.repo.FindByID(id)
	return payment, mapNotFound(err, "payment")
}

func (s *PaymentService) GetAllPayments(limit, offset int) ([]domain.Payment, error) {
	return s.repo.FindAll(limit, offset)
}

func (s *PaymentService) GetPaymentsByInvoice(invoiceID uint) ([]domain.Payment, error) {
	return s.repo.FindByInvoiceID(invoiceID)
}

// UpdatePayment changes a payment's date, amount, method, transaction ID and
// notes. The invoice can't be changed, and the overpayment check applies.
func (s *PaymentService) UpdatePayment(id uint, updates domain.Payment) (domain.Payment, error) {
	existing, err := s.repo.FindByID(id)
	if err != nil {
		return domain.Payment{}, mapNotFound(err, "payment")
	}

	existing.Amount = domain.RoundMoney(updates.Amount)
	existing.PaymentMethod = updates.PaymentMethod
	existing.TransactionID = updates.TransactionID
	existing.Notes = updates.Notes
	if !updates.PaymentDate.IsZero() {
		existing.PaymentDate = updates.PaymentDate
	}

	updated, err := s.repo.UpdateChecked(existing, paymentGuard(existing.Amount))
	return updated, mapNotFound(err, "invoice")
}

func (s *PaymentService) DeletePayment(id uint) error {
	return mapNotFound(s.repo.Delete(id), "payment")
}

// HandlePetDeleted deletes the invoices of a pet that client-service
// deleted. Invoices with payments are kept: client-service refuses to
// delete such a pet, so one exists only if a payment raced the deletion,
// and payment history must not be lost. It is idempotent.
func (s *InvoiceService) HandlePetDeleted(event events.Event) error {
	deleted, kept, err := s.repo.DeleteUnpaidByPetID(event.PetID)
	if err != nil {
		return err
	}
	log := logrus.WithFields(logrus.Fields{"pet_id": event.PetID, "deleted": deleted, "kept": kept})
	if kept > 0 {
		log.Warn("Deleted pet still has invoices with payments; kept them")
		return nil
	}
	log.Info("Deleted invoices of deleted pet")
	return nil
}
