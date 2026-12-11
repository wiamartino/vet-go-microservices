package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"billing-service/application"
	"billing-service/domain"
)

type InvoiceController struct {
	service *application.InvoiceService
}

func NewInvoiceController(service *application.InvoiceService) *InvoiceController {
	return &InvoiceController{service: service}
}

// CreateInvoice creates a new invoice
func (ctrl *InvoiceController) CreateInvoice(c *gin.Context) {
	var invoice domain.Invoice
	if err := c.ShouldBindJSON(&invoice); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	createdInvoice, err := ctrl.service.CreateInvoice(invoice, c.GetHeader("Authorization"))
	if err != nil {
		logrus.WithError(err).Error("Failed to create invoice")
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    createdInvoice,
	})
}

// GetInvoice retrieves an invoice by ID
func (ctrl *InvoiceController) GetInvoice(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid invoice ID",
		})
		return
	}

	invoice, err := ctrl.service.GetInvoice(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Invoice not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    invoice,
	})
}

// GetAllInvoices retrieves all invoices with pagination
func (ctrl *InvoiceController) GetAllInvoices(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	invoices, err := ctrl.service.GetAllInvoices(limit, offset)
	if err != nil {
		logrus.WithError(err).Error("Failed to retrieve invoices")
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to retrieve invoices",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    invoices,
	})
}

// GetInvoicesByClient retrieves invoices for a specific client
func (ctrl *InvoiceController) GetInvoicesByClient(c *gin.Context) {
	clientID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid client ID",
		})
		return
	}

	invoices, err := ctrl.service.GetInvoicesByClient(uint(clientID))
	if err != nil {
		logrus.WithError(err).Error("Failed to retrieve client invoices")
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to retrieve client invoices",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    invoices,
	})
}

// GetInvoicesByPet retrieves invoices for a specific pet
func (ctrl *InvoiceController) GetInvoicesByPet(c *gin.Context) {
	petID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid pet ID",
		})
		return
	}

	invoices, err := ctrl.service.GetInvoicesByPet(uint(petID))
	if err != nil {
		logrus.WithError(err).Error("Failed to retrieve pet invoices")
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to retrieve pet invoices",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    invoices,
	})
}

// GetInvoicesByStatus retrieves invoices by status
func (ctrl *InvoiceController) GetInvoicesByStatus(c *gin.Context) {
	status := c.Param("status")

	invoices, err := ctrl.service.GetInvoicesByStatus(status)
	if err != nil {
		logrus.WithError(err).Error("Failed to retrieve invoices by status")
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to retrieve invoices",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    invoices,
	})
}

// GetOverdueInvoices retrieves all overdue invoices
func (ctrl *InvoiceController) GetOverdueInvoices(c *gin.Context) {
	invoices, err := ctrl.service.GetOverdueInvoices()
	if err != nil {
		logrus.WithError(err).Error("Failed to retrieve overdue invoices")
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to retrieve overdue invoices",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    invoices,
	})
}

// UpdateInvoice updates an existing invoice
func (ctrl *InvoiceController) UpdateInvoice(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid invoice ID",
		})
		return
	}

	var updates domain.Invoice
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	updatedInvoice, err := ctrl.service.UpdateInvoice(uint(id), updates)
	if err != nil {
		logrus.WithError(err).Error("Failed to update invoice")
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    updatedInvoice,
	})
}

// DeleteInvoice deletes an invoice
func (ctrl *InvoiceController) DeleteInvoice(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid invoice ID",
		})
		return
	}

	if err := ctrl.service.DeleteInvoice(uint(id)); err != nil {
		logrus.WithError(err).Error("Failed to delete invoice")
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Invoice deleted successfully",
	})
}

// CancelInvoice cancels an invoice
func (ctrl *InvoiceController) CancelInvoice(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid invoice ID",
		})
		return
	}

	if err := ctrl.service.CancelInvoice(uint(id)); err != nil {
		logrus.WithError(err).Error("Failed to cancel invoice")
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Invoice cancelled successfully",
	})
}

type PaymentController struct {
	service *application.PaymentService
}

func NewPaymentController(service *application.PaymentService) *PaymentController {
	return &PaymentController{service: service}
}

// CreatePayment creates a new payment
func (ctrl *PaymentController) CreatePayment(c *gin.Context) {
	var payment domain.Payment
	if err := c.ShouldBindJSON(&payment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	// Get user ID from context (set by auth middleware)
	if userID, exists := c.Get("user_id"); exists {
		payment.ProcessedBy = userID.(uint)
	}

	createdPayment, err := ctrl.service.CreatePayment(payment)
	if err != nil {
		logrus.WithError(err).Error("Failed to create payment")
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    createdPayment,
	})
}

// GetPayment retrieves a payment by ID
func (ctrl *PaymentController) GetPayment(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid payment ID",
		})
		return
	}

	payment, err := ctrl.service.GetPayment(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Payment not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    payment,
	})
}

// GetAllPayments retrieves all payments with pagination
func (ctrl *PaymentController) GetAllPayments(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	payments, err := ctrl.service.GetAllPayments(limit, offset)
	if err != nil {
		logrus.WithError(err).Error("Failed to retrieve payments")
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to retrieve payments",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    payments,
	})
}

// GetPaymentsByInvoice retrieves payments for a specific invoice
func (ctrl *PaymentController) GetPaymentsByInvoice(c *gin.Context) {
	invoiceID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid invoice ID",
		})
		return
	}

	payments, err := ctrl.service.GetPaymentsByInvoice(uint(invoiceID))
	if err != nil {
		logrus.WithError(err).Error("Failed to retrieve invoice payments")
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to retrieve invoice payments",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    payments,
	})
}

// UpdatePayment updates an existing payment
func (ctrl *PaymentController) UpdatePayment(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid payment ID",
		})
		return
	}

	var updates domain.Payment
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	updatedPayment, err := ctrl.service.UpdatePayment(uint(id), updates)
	if err != nil {
		logrus.WithError(err).Error("Failed to update payment")
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    updatedPayment,
	})
}

// DeletePayment deletes a payment
func (ctrl *PaymentController) DeletePayment(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid payment ID",
		})
		return
	}

	if err := ctrl.service.DeletePayment(uint(id)); err != nil {
		logrus.WithError(err).Error("Failed to delete payment")
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Payment deleted successfully",
	})
}
