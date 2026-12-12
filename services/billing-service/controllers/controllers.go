package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"billing-service/application"
	"billing-service/domain"
	sharedErrors "github.com/vet-go/shared/errors"
	"github.com/vet-go/shared/response"
)

type InvoiceController struct {
	service *application.InvoiceService
}

func NewInvoiceController(service *application.InvoiceService) *InvoiceController {
	return &InvoiceController{service: service}
}

// @Summary Create invoice
// @Description Create an invoice for a client's pet. Totals are computed from the items; client and pet are checked in client-service.
// @Tags Invoices
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param invoice body domain.Invoice true "Invoice with at least one item"
// @Success 201 {object} response.SuccessResponse{data=domain.Invoice}
// @Failure 400 {object} response.ErrorResponse
// @Failure 502 {object} response.ErrorResponse
// @Router /invoices [post]
func (ctrl *InvoiceController) CreateInvoice(c *gin.Context) {
	var invoice domain.Invoice
	if err := c.ShouldBindJSON(&invoice); err != nil {
		response.RespondWithError(c, http.StatusBadRequest, err.Error())
		return
	}

	created, err := ctrl.service.CreateInvoice(invoice, c.GetHeader("Authorization"))
	if err != nil {
		respondError(c, err, "Failed to create invoice")
		return
	}
	response.RespondWithCreated(c, created)
}

// @Summary Get invoice
// @Tags Invoices
// @Produce json
// @Security BearerAuth
// @Param id path int true "Invoice ID"
// @Success 200 {object} response.SuccessResponse{data=domain.Invoice}
// @Failure 404 {object} response.ErrorResponse
// @Router /invoices/{id} [get]
func (ctrl *InvoiceController) GetInvoice(c *gin.Context) {
	id, ok := parseID(c, "invoice")
	if !ok {
		return
	}
	invoice, err := ctrl.service.GetInvoice(id)
	if err != nil {
		respondError(c, err, "Failed to retrieve invoice")
		return
	}
	response.RespondWithOK(c, invoice)
}

// @Summary List invoices
// @Tags Invoices
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Page size (default 10)"
// @Param offset query int false "Offset (default 0)"
// @Success 200 {object} response.SuccessResponse{data=[]domain.Invoice}
// @Router /invoices [get]
func (ctrl *InvoiceController) GetAllInvoices(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	invoices, err := ctrl.service.GetAllInvoices(limit, offset)
	if err != nil {
		respondError(c, err, "Failed to retrieve invoices")
		return
	}
	response.RespondWithOK(c, invoices)
}

// @Summary List a client's invoices
// @Tags Invoices
// @Produce json
// @Security BearerAuth
// @Param id path int true "Client ID"
// @Success 200 {object} response.SuccessResponse{data=[]domain.Invoice}
// @Router /clients/{id}/invoices [get]
func (ctrl *InvoiceController) GetInvoicesByClient(c *gin.Context) {
	clientID, ok := parseID(c, "client")
	if !ok {
		return
	}
	invoices, err := ctrl.service.GetInvoicesByClient(clientID)
	if err != nil {
		respondError(c, err, "Failed to retrieve client invoices")
		return
	}
	response.RespondWithOK(c, invoices)
}

// @Summary List a pet's invoices
// @Tags Invoices
// @Produce json
// @Security BearerAuth
// @Param id path int true "Pet ID"
// @Success 200 {object} response.SuccessResponse{data=[]domain.Invoice}
// @Router /pets/{id}/invoices [get]
func (ctrl *InvoiceController) GetInvoicesByPet(c *gin.Context) {
	petID, ok := parseID(c, "pet")
	if !ok {
		return
	}
	invoices, err := ctrl.service.GetInvoicesByPet(petID)
	if err != nil {
		respondError(c, err, "Failed to retrieve pet invoices")
		return
	}
	response.RespondWithOK(c, invoices)
}

// @Summary List invoices by status
// @Tags Invoices
// @Produce json
// @Security BearerAuth
// @Param status path string true "Status (pending, partial, paid, overdue, cancelled)"
// @Success 200 {object} response.SuccessResponse{data=[]domain.Invoice}
// @Router /invoices/status/{status} [get]
func (ctrl *InvoiceController) GetInvoicesByStatus(c *gin.Context) {
	invoices, err := ctrl.service.GetInvoicesByStatus(c.Param("status"))
	if err != nil {
		respondError(c, err, "Failed to retrieve invoices by status")
		return
	}
	response.RespondWithOK(c, invoices)
}

// @Summary List overdue invoices
// @Tags Invoices
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.SuccessResponse{data=[]domain.Invoice}
// @Router /invoices/overdue [get]
func (ctrl *InvoiceController) GetOverdueInvoices(c *gin.Context) {
	invoices, err := ctrl.service.GetOverdueInvoices()
	if err != nil {
		respondError(c, err, "Failed to retrieve overdue invoices")
		return
	}
	response.RespondWithOK(c, invoices)
}

// @Summary Update invoice
// @Description Change the due date, notes, appointment or items. Totals, paid amount, balance and status are recomputed.
// @Tags Invoices
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Invoice ID"
// @Param invoice body domain.InvoiceUpdate true "Fields to change"
// @Success 200 {object} response.SuccessResponse{data=domain.Invoice}
// @Failure 404 {object} response.ErrorResponse
// @Failure 409 {object} response.ErrorResponse
// @Router /invoices/{id} [put]
func (ctrl *InvoiceController) UpdateInvoice(c *gin.Context) {
	id, ok := parseID(c, "invoice")
	if !ok {
		return
	}
	var updates domain.InvoiceUpdate
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.RespondWithError(c, http.StatusBadRequest, err.Error())
		return
	}

	updated, err := ctrl.service.UpdateInvoice(id, updates)
	if err != nil {
		respondError(c, err, "Failed to update invoice")
		return
	}
	response.RespondWithOK(c, updated)
}

// @Summary Delete invoice
// @Description Delete an invoice without payments (cancel one that has payments instead).
// @Tags Invoices
// @Security BearerAuth
// @Param id path int true "Invoice ID"
// @Success 204
// @Failure 404 {object} response.ErrorResponse
// @Failure 409 {object} response.ErrorResponse
// @Router /invoices/{id} [delete]
func (ctrl *InvoiceController) DeleteInvoice(c *gin.Context) {
	id, ok := parseID(c, "invoice")
	if !ok {
		return
	}
	if err := ctrl.service.DeleteInvoice(id); err != nil {
		respondError(c, err, "Failed to delete invoice")
		return
	}
	response.RespondWithNoContent(c)
}

// @Summary Cancel invoice
// @Tags Invoices
// @Produce json
// @Security BearerAuth
// @Param id path int true "Invoice ID"
// @Success 200 {object} response.SuccessResponse{data=domain.Invoice}
// @Failure 404 {object} response.ErrorResponse
// @Failure 409 {object} response.ErrorResponse
// @Router /invoices/{id}/cancel [patch]
func (ctrl *InvoiceController) CancelInvoice(c *gin.Context) {
	id, ok := parseID(c, "invoice")
	if !ok {
		return
	}
	cancelled, err := ctrl.service.CancelInvoice(id)
	if err != nil {
		respondError(c, err, "Failed to cancel invoice")
		return
	}
	response.RespondWithOK(c, cancelled)
}

type PaymentController struct {
	service *application.PaymentService
}

func NewPaymentController(service *application.PaymentService) *PaymentController {
	return &PaymentController{service: service}
}

// @Summary Record payment
// @Description Record a payment against an invoice. Overpayments and payments on cancelled invoices are refused.
// @Tags Payments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payment body domain.Payment true "Payment"
// @Success 201 {object} response.SuccessResponse{data=domain.Payment}
// @Failure 400 {object} response.ErrorResponse
// @Failure 409 {object} response.ErrorResponse
// @Router /payments [post]
func (ctrl *PaymentController) CreatePayment(c *gin.Context) {
	var payment domain.Payment
	if err := c.ShouldBindJSON(&payment); err != nil {
		response.RespondWithError(c, http.StatusBadRequest, err.Error())
		return
	}

	// Recorded as processed by the authenticated user.
	if userID, exists := c.Get("user_id"); exists {
		if id, ok := userID.(uint); ok {
			payment.ProcessedBy = id
		}
	}

	created, err := ctrl.service.CreatePayment(payment)
	if err != nil {
		respondError(c, err, "Failed to create payment")
		return
	}
	response.RespondWithCreated(c, created)
}

// @Summary Get payment
// @Tags Payments
// @Produce json
// @Security BearerAuth
// @Param id path int true "Payment ID"
// @Success 200 {object} response.SuccessResponse{data=domain.Payment}
// @Failure 404 {object} response.ErrorResponse
// @Router /payments/{id} [get]
func (ctrl *PaymentController) GetPayment(c *gin.Context) {
	id, ok := parseID(c, "payment")
	if !ok {
		return
	}
	payment, err := ctrl.service.GetPayment(id)
	if err != nil {
		respondError(c, err, "Failed to retrieve payment")
		return
	}
	response.RespondWithOK(c, payment)
}

// @Summary List payments
// @Tags Payments
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Page size (default 10)"
// @Param offset query int false "Offset (default 0)"
// @Success 200 {object} response.SuccessResponse{data=[]domain.Payment}
// @Router /payments [get]
func (ctrl *PaymentController) GetAllPayments(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	payments, err := ctrl.service.GetAllPayments(limit, offset)
	if err != nil {
		respondError(c, err, "Failed to retrieve payments")
		return
	}
	response.RespondWithOK(c, payments)
}

// @Summary List an invoice's payments
// @Tags Payments
// @Produce json
// @Security BearerAuth
// @Param id path int true "Invoice ID"
// @Success 200 {object} response.SuccessResponse{data=[]domain.Payment}
// @Router /invoices/{id}/payments [get]
func (ctrl *PaymentController) GetPaymentsByInvoice(c *gin.Context) {
	invoiceID, ok := parseID(c, "invoice")
	if !ok {
		return
	}
	payments, err := ctrl.service.GetPaymentsByInvoice(invoiceID)
	if err != nil {
		respondError(c, err, "Failed to retrieve invoice payments")
		return
	}
	response.RespondWithOK(c, payments)
}

// @Summary Update payment
// @Description Change a payment's date, amount, method, transaction ID or notes; the overpayment check applies.
// @Tags Payments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Payment ID"
// @Param payment body domain.Payment true "Payment"
// @Success 200 {object} response.SuccessResponse{data=domain.Payment}
// @Failure 404 {object} response.ErrorResponse
// @Failure 409 {object} response.ErrorResponse
// @Router /payments/{id} [put]
func (ctrl *PaymentController) UpdatePayment(c *gin.Context) {
	id, ok := parseID(c, "payment")
	if !ok {
		return
	}
	var updates domain.Payment
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.RespondWithError(c, http.StatusBadRequest, err.Error())
		return
	}

	updated, err := ctrl.service.UpdatePayment(id, updates)
	if err != nil {
		respondError(c, err, "Failed to update payment")
		return
	}
	response.RespondWithOK(c, updated)
}

// @Summary Delete payment
// @Description Delete a payment; the invoice's paid amount, balance and status are recomputed.
// @Tags Payments
// @Security BearerAuth
// @Param id path int true "Payment ID"
// @Success 204
// @Failure 404 {object} response.ErrorResponse
// @Router /payments/{id} [delete]
func (ctrl *PaymentController) DeletePayment(c *gin.Context) {
	id, ok := parseID(c, "payment")
	if !ok {
		return
	}
	if err := ctrl.service.DeletePayment(id); err != nil {
		respondError(c, err, "Failed to delete payment")
		return
	}
	response.RespondWithNoContent(c)
}

// parseID reads a positive integer path parameter, answering 400 itself
// when it is missing or malformed.
func parseID(c *gin.Context, what string) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || id == 0 {
		response.RespondWithError(c, http.StatusBadRequest, "Invalid "+what+" ID")
		return 0, false
	}
	return uint(id), true
}

// respondError answers with the status a business-rule error carries, or
// with a generic 500 (logging the cause) for anything unexpected.
func respondError(c *gin.Context, err error, internalMsg string) {
	var svcErr *application.ServiceError
	if errors.As(err, &svcErr) {
		response.RespondWithError(c, svcErr.Status, svcErr.Message)
		return
	}
	logrus.WithError(err).Error(internalMsg)
	response.RespondWithAppError(c, sharedErrors.NewInternalError(internalMsg))
}
