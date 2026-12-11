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

	// Calculate total from items
	totalAmount := 0.0
	for i := range invoice.Items {
		invoice.Items[i].Amount = float64(invoice.Items[i].Quantity) * invoice.Items[i].UnitPrice
		totalAmount += invoice.Items[i].Amount
	}
	invoice.TotalAmount = totalAmount
	invoice.PaidAmount = 0
	invoice.Balance = totalAmount
	invoice.Status = "pending"

	// Set issue date if not provided
	if invoice.IssueDate.IsZero() {
		invoice.IssueDate = time.Now()
	}

	return s.repo.Create(invoice)
}

func (s *InvoiceService) GetInvoice(id uint) (domain.Invoice, error) {
	return s.repo.FindByID(id)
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

func (s *InvoiceService) UpdateInvoice(id uint, updates domain.Invoice) (domain.Invoice, error) {
	existing, err := s.repo.FindByID(id)
	if err != nil {
		return domain.Invoice{}, err
	}

	// Cannot update paid or cancelled invoices
	if existing.Status == "paid" || existing.Status == "cancelled" {
		return domain.Invoice{}, errors.New("cannot update paid or cancelled invoices")
	}

	updates.ID = id
	return s.repo.Update(updates)
}

func (s *InvoiceService) DeleteInvoice(id uint) error {
	invoice, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	// Cannot delete paid invoices
	if invoice.Status == "paid" {
		return errors.New("cannot delete paid invoices")
	}

	return s.repo.Delete(id)
}

func (s *InvoiceService) CancelInvoice(id uint) error {
	invoice, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if invoice.Status == "paid" {
		return errors.New("cannot cancel paid invoices")
	}

	return s.repo.UpdateStatus(id, "cancelled")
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
		return errors.New("failed to validate client")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return errors.New("client not found")
	}

	return nil
}

func (s *InvoiceService) validatePet(petID, clientID uint, authHeader string) error {
	url := fmt.Sprintf("%s/api/v1/pets/%d", s.clientServiceURL, petID)
	resp, err := s.getFromClientService(url, authHeader)
	if err != nil {
		logrus.WithError(err).Error("Failed to validate pet")
		return errors.New("failed to validate pet")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return errors.New("pet not found")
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
		return errors.New("pet does not belong to the specified client")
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

func (s *PaymentService) CreatePayment(payment domain.Payment) (domain.Payment, error) {
	// Validate invoice exists
	invoice, err := s.invoiceRepo.FindByID(payment.InvoiceID)
	if err != nil {
		return domain.Payment{}, errors.New("invoice not found")
	}

	// Cannot pay cancelled invoices
	if invoice.Status == "cancelled" {
		return domain.Payment{}, errors.New("cannot pay cancelled invoices")
	}

	// Cannot overpay
	if payment.Amount > invoice.Balance {
		return domain.Payment{}, fmt.Errorf("payment amount (%.2f) exceeds invoice balance (%.2f)", payment.Amount, invoice.Balance)
	}

	// Set payment date if not provided
	if payment.PaymentDate.IsZero() {
		payment.PaymentDate = time.Now()
	}

	// Create payment
	createdPayment, err := s.repo.Create(payment)
	if err != nil {
		return domain.Payment{}, err
	}

	// Recalculate invoice balance and update status
	if err := s.invoiceRepo.CalculateBalance(payment.InvoiceID); err != nil {
		logrus.WithError(err).Error("Failed to update invoice balance")
	}

	return createdPayment, nil
}

func (s *PaymentService) GetPayment(id uint) (domain.Payment, error) {
	return s.repo.FindByID(id)
}

func (s *PaymentService) GetAllPayments(limit, offset int) ([]domain.Payment, error) {
	return s.repo.FindAll(limit, offset)
}

func (s *PaymentService) GetPaymentsByInvoice(invoiceID uint) ([]domain.Payment, error) {
	return s.repo.FindByInvoiceID(invoiceID)
}

func (s *PaymentService) UpdatePayment(id uint, updates domain.Payment) (domain.Payment, error) {
	existing, err := s.repo.FindByID(id)
	if err != nil {
		return domain.Payment{}, err
	}

	updates.ID = id
	updates.InvoiceID = existing.InvoiceID // Cannot change invoice

	updatedPayment, err := s.repo.Update(updates)
	if err != nil {
		return domain.Payment{}, err
	}

	// Recalculate invoice balance
	if err := s.invoiceRepo.CalculateBalance(existing.InvoiceID); err != nil {
		logrus.WithError(err).Error("Failed to update invoice balance")
	}

	return updatedPayment, nil
}

func (s *PaymentService) DeletePayment(id uint) error {
	payment, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if err := s.repo.Delete(id); err != nil {
		return err
	}

	// Recalculate invoice balance
	if err := s.invoiceRepo.CalculateBalance(payment.InvoiceID); err != nil {
		logrus.WithError(err).Error("Failed to update invoice balance")
	}

	return nil
}
