package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"github.com/vet-go/appointment-service/application"
	"github.com/vet-go/appointment-service/domain"
	sharedErrors "github.com/vet-go/shared/errors"
	"github.com/vet-go/shared/response"
)

type VeterinarianController struct {
	service *application.VeterinarianService
}

func NewVeterinarianController(service *application.VeterinarianService) *VeterinarianController {
	return &VeterinarianController{service: service}
}

// @Summary List all veterinarians
// @Description Get a list of all veterinarians
// @Tags Veterinarians
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {array} domain.Veterinarian
// @Router /veterinarians [get]
func (ctrl *VeterinarianController) ListVeterinarians(c *gin.Context) {
	vets, err := ctrl.service.FindAll()
	if err != nil {
		logrus.WithError(err).Error("Failed to list veterinarians")
		response.RespondWithAppError(c, sharedErrors.NewInternalError("Failed to list veterinarians"))
		return
	}

	response.RespondWithSuccess(c, http.StatusOK, vets)
}

// @Summary List active veterinarians
// @Description Get a list of active veterinarians
// @Tags Veterinarians
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {array} domain.Veterinarian
// @Router /veterinarians/active [get]
func (ctrl *VeterinarianController) ListActiveVeterinarians(c *gin.Context) {
	vets, err := ctrl.service.FindActive()
	if err != nil {
		logrus.WithError(err).Error("Failed to list active veterinarians")
		response.RespondWithAppError(c, sharedErrors.NewInternalError("Failed to list active veterinarians"))
		return
	}

	response.RespondWithSuccess(c, http.StatusOK, vets)
}

// @Summary Get veterinarian by ID
// @Description Get a single veterinarian by ID
// @Tags Veterinarians
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Veterinarian ID"
// @Success 200 {object} domain.Veterinarian
// @Router /veterinarians/{id} [get]
func (ctrl *VeterinarianController) GetVeterinarian(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("Invalid veterinarian ID"))
		return
	}

	vet, err := ctrl.service.FindByID(uint(id))
	if err != nil {
		logrus.WithError(err).Errorf("Failed to find veterinarian with ID %d", id)
		response.RespondWithAppError(c, sharedErrors.NewNotFoundError("Veterinarian not found"))
		return
	}

	response.RespondWithSuccess(c, http.StatusOK, vet)
}

// @Summary Get veterinarians by specialty
// @Description Get veterinarians filtered by specialty
// @Tags Veterinarians
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param specialty query string true "Specialty"
// @Success 200 {array} domain.Veterinarian
// @Router /veterinarians/specialty [get]
func (ctrl *VeterinarianController) GetVeterinariansBySpecialty(c *gin.Context) {
	specialty := c.Query("specialty")
	if specialty == "" {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("Specialty parameter is required"))
		return
	}

	vets, err := ctrl.service.FindBySpecialty(specialty)
	if err != nil {
		logrus.WithError(err).Errorf("Failed to find veterinarians with specialty %s", specialty)
		response.RespondWithAppError(c, sharedErrors.NewInternalError("Failed to retrieve veterinarians"))
		return
	}

	response.RespondWithSuccess(c, http.StatusOK, vets)
}

// @Summary Create veterinarian
// @Description Create a new veterinarian
// @Tags Veterinarians
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param veterinarian body domain.Veterinarian true "Veterinarian data"
// @Success 201 {object} domain.Veterinarian
// @Router /veterinarians [post]
func (ctrl *VeterinarianController) CreateVeterinarian(c *gin.Context) {
	var vet domain.Veterinarian
	if err := c.ShouldBindJSON(&vet); err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError(err.Error()))
		return
	}

	if err := ctrl.service.Create(&vet); err != nil {
		logrus.WithError(err).Error("Failed to create veterinarian")
		response.RespondWithAppError(c, sharedErrors.NewInternalError(err.Error()))
		return
	}

	response.RespondWithCreated(c, vet)
}

// @Summary Update veterinarian
// @Description Update an existing veterinarian
// @Tags Veterinarians
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Veterinarian ID"
// @Param veterinarian body domain.Veterinarian true "Veterinarian data"
// @Success 200 {object} domain.Veterinarian
// @Router /veterinarians/{id} [put]
func (ctrl *VeterinarianController) UpdateVeterinarian(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("Invalid veterinarian ID"))
		return
	}

	var vet domain.Veterinarian
	if err := c.ShouldBindJSON(&vet); err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError(err.Error()))
		return
	}

	vet.ID = uint(id)
	if err := ctrl.service.Update(&vet); err != nil {
		logrus.WithError(err).Errorf("Failed to update veterinarian with ID %d", id)
		response.RespondWithAppError(c, sharedErrors.NewInternalError(err.Error()))
		return
	}

	response.RespondWithSuccess(c, http.StatusOK, vet)
}

// @Summary Delete veterinarian
// @Description Delete a veterinarian by ID
// @Tags Veterinarians
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Veterinarian ID"
// @Success 204
// @Router /veterinarians/{id} [delete]
func (ctrl *VeterinarianController) DeleteVeterinarian(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("Invalid veterinarian ID"))
		return
	}

	if err := ctrl.service.Delete(uint(id)); err != nil {
		logrus.WithError(err).Errorf("Failed to delete veterinarian with ID %d", id)
		response.RespondWithAppError(c, sharedErrors.NewNotFoundError("Veterinarian not found"))
		return
	}

	c.Status(http.StatusNoContent)
}
