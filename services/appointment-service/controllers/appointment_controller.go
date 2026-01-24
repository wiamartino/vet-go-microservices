package controllers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"github.com/vet-go/appointment-service/application"
	"github.com/vet-go/appointment-service/domain"
	sharedErrors "github.com/vet-go/shared/errors"
	"github.com/vet-go/shared/response"
)

type AppointmentController struct {
	service *application.AppointmentService
}

func NewAppointmentController(service *application.AppointmentService) *AppointmentController {
	return &AppointmentController{service: service}
}

// @Summary List all appointments
// @Description Get a list of all appointments
// @Tags Appointments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {array} domain.Appointment
// @Router /appointments [get]
func (ctrl *AppointmentController) ListAppointments(c *gin.Context) {
	appointments, err := ctrl.service.FindAll()
	if err != nil {
		logrus.WithError(err).Error("Failed to list appointments")
		response.RespondWithAppError(c, sharedErrors.NewInternalError("Failed to list appointments"))
		return
	}

	response.RespondWithSuccess(c, http.StatusOK, appointments)
}

// @Summary Get appointment by ID
// @Description Get a single appointment by ID
// @Tags Appointments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Appointment ID"
// @Success 200 {object} domain.Appointment
// @Router /appointments/{id} [get]
func (ctrl *AppointmentController) GetAppointment(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("Invalid appointment ID"))
		return
	}

	appointment, err := ctrl.service.FindByID(uint(id))
	if err != nil {
		logrus.WithError(err).Errorf("Failed to find appointment with ID %d", id)
		response.RespondWithAppError(c, sharedErrors.NewNotFoundError("Appointment not found"))
		return
	}

	response.RespondWithSuccess(c, http.StatusOK, appointment)
}

// @Summary Get appointments by pet
// @Description Get all appointments for a specific pet
// @Tags Appointments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param petId path int true "Pet ID"
// @Success 200 {array} domain.Appointment
// @Router /pets/{petId}/appointments [get]
func (ctrl *AppointmentController) GetAppointmentsByPet(c *gin.Context) {
	petIDParam := c.Param("petId")
	petID, err := strconv.ParseUint(petIDParam, 10, 32)
	if err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("Invalid pet ID"))
		return
	}

	appointments, err := ctrl.service.FindByPetID(uint(petID))
	if err != nil {
		logrus.WithError(err).Errorf("Failed to find appointments for pet %d", petID)
		response.RespondWithAppError(c, sharedErrors.NewInternalError("Failed to retrieve appointments"))
		return
	}

	response.RespondWithSuccess(c, http.StatusOK, appointments)
}

// @Summary Get appointments by client
// @Description Get all appointments for a specific client
// @Tags Appointments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param clientId path int true "Client ID"
// @Success 200 {array} domain.Appointment
// @Router /clients/{clientId}/appointments [get]
func (ctrl *AppointmentController) GetAppointmentsByClient(c *gin.Context) {
	clientIDParam := c.Param("clientId")
	clientID, err := strconv.ParseUint(clientIDParam, 10, 32)
	if err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("Invalid client ID"))
		return
	}

	appointments, err := ctrl.service.FindByClientID(uint(clientID))
	if err != nil {
		logrus.WithError(err).Errorf("Failed to find appointments for client %d", clientID)
		response.RespondWithAppError(c, sharedErrors.NewInternalError("Failed to retrieve appointments"))
		return
	}

	response.RespondWithSuccess(c, http.StatusOK, appointments)
}

// @Summary Get appointments by veterinarian
// @Description Get all appointments for a specific veterinarian
// @Tags Appointments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param veterinarianId path int true "Veterinarian ID"
// @Success 200 {array} domain.Appointment
// @Router /veterinarians/{veterinarianId}/appointments [get]
func (ctrl *AppointmentController) GetAppointmentsByVeterinarian(c *gin.Context) {
	vetIDParam := c.Param("id")
	vetID, err := strconv.ParseUint(vetIDParam, 10, 32)
	if err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("Invalid veterinarian ID"))
		return
	}

	appointments, err := ctrl.service.FindByVeterinarianID(uint(vetID))
	if err != nil {
		logrus.WithError(err).Errorf("Failed to find appointments for veterinarian %d", vetID)
		response.RespondWithAppError(c, sharedErrors.NewInternalError("Failed to retrieve appointments"))
		return
	}

	response.RespondWithSuccess(c, http.StatusOK, appointments)
}

// @Summary Get appointments by date range
// @Description Get appointments within a date range
// @Tags Appointments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param start query string true "Start date (RFC3339)"
// @Param end query string true "End date (RFC3339)"
// @Success 200 {array} domain.Appointment
// @Router /appointments/range [get]
func (ctrl *AppointmentController) GetAppointmentsByDateRange(c *gin.Context) {
	startStr := c.Query("start")
	endStr := c.Query("end")

	if startStr == "" || endStr == "" {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("Start and end dates are required"))
		return
	}

	start, err := time.Parse(time.RFC3339, startStr)
	if err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("Invalid start date format"))
		return
	}

	end, err := time.Parse(time.RFC3339, endStr)
	if err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("Invalid end date format"))
		return
	}

	appointments, err := ctrl.service.FindByDateRange(start, end)
	if err != nil {
		logrus.WithError(err).Error("Failed to find appointments by date range")
		response.RespondWithAppError(c, sharedErrors.NewInternalError(err.Error()))
		return
	}

	response.RespondWithSuccess(c, http.StatusOK, appointments)
}

// @Summary Get appointments by status
// @Description Get appointments filtered by status
// @Tags Appointments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param status query string true "Appointment status"
// @Success 200 {array} domain.Appointment
// @Router /appointments/status [get]
func (ctrl *AppointmentController) GetAppointmentsByStatus(c *gin.Context) {
	statusStr := c.Query("status")
	if statusStr == "" {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("Status parameter is required"))
		return
	}

	appointments, err := ctrl.service.FindByStatus(domain.AppointmentStatus(statusStr))
	if err != nil {
		logrus.WithError(err).Errorf("Failed to find appointments with status %s", statusStr)
		response.RespondWithAppError(c, sharedErrors.NewInternalError("Failed to retrieve appointments"))
		return
	}

	response.RespondWithSuccess(c, http.StatusOK, appointments)
}

// @Summary Create appointment
// @Description Create a new appointment
// @Tags Appointments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param appointment body domain.Appointment true "Appointment data"
// @Success 201 {object} domain.Appointment
// @Router /appointments [post]
func (ctrl *AppointmentController) CreateAppointment(c *gin.Context) {
	var appointment domain.Appointment
	if err := c.ShouldBindJSON(&appointment); err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError(err.Error()))
		return
	}

	if err := ctrl.service.Create(&appointment); err != nil {
		logrus.WithError(err).Error("Failed to create appointment")
		response.RespondWithAppError(c, sharedErrors.NewInternalError(err.Error()))
		return
	}

	response.RespondWithCreated(c, appointment)
}

// @Summary Update appointment
// @Description Update an existing appointment
// @Tags Appointments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Appointment ID"
// @Param appointment body domain.Appointment true "Appointment data"
// @Success 200 {object} domain.Appointment
// @Router /appointments/{id} [put]
func (ctrl *AppointmentController) UpdateAppointment(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("Invalid appointment ID"))
		return
	}

	var appointment domain.Appointment
	if err := c.ShouldBindJSON(&appointment); err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError(err.Error()))
		return
	}

	appointment.ID = uint(id)
	if err := ctrl.service.Update(&appointment); err != nil {
		logrus.WithError(err).Errorf("Failed to update appointment with ID %d", id)
		response.RespondWithAppError(c, sharedErrors.NewInternalError(err.Error()))
		return
	}

	response.RespondWithSuccess(c, http.StatusOK, appointment)
}

// @Summary Update appointment status
// @Description Update the status of an appointment
// @Tags Appointments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Appointment ID"
// @Param status body object{status=string} true "New status"
// @Success 200 {object} domain.Appointment
// @Router /appointments/{id}/status [patch]
func (ctrl *AppointmentController) UpdateAppointmentStatus(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("Invalid appointment ID"))
		return
	}

	var req struct {
		Status domain.AppointmentStatus `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError(err.Error()))
		return
	}

	if err := ctrl.service.UpdateStatus(uint(id), req.Status); err != nil {
		logrus.WithError(err).Errorf("Failed to update appointment status for ID %d", id)
		response.RespondWithAppError(c, sharedErrors.NewInternalError(err.Error()))
		return
	}

	appointment, _ := ctrl.service.FindByID(uint(id))
	response.RespondWithSuccess(c, http.StatusOK, appointment)
}

// @Summary Delete appointment
// @Description Delete an appointment by ID
// @Tags Appointments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Appointment ID"
// @Success 204
// @Router /appointments/{id} [delete]
func (ctrl *AppointmentController) DeleteAppointment(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("Invalid appointment ID"))
		return
	}

	if err := ctrl.service.Delete(uint(id)); err != nil {
		logrus.WithError(err).Errorf("Failed to delete appointment with ID %d", id)
		response.RespondWithAppError(c, sharedErrors.NewNotFoundError("Appointment not found"))
		return
	}

	c.Status(http.StatusNoContent)
}
