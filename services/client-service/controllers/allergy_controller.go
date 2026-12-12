package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/vet-go/client-service/application"
	"github.com/vet-go/client-service/domain"
	sharedErrors "github.com/vet-go/shared/errors"
	"github.com/vet-go/shared/response"
)

type AllergyController struct {
	service *application.AllergyService
}

func NewAllergyController(service *application.AllergyService) *AllergyController {
	return &AllergyController{service: service}
}

// parseID reads a positive integer path parameter, answering 400 itself
// when it is missing or malformed.
func parseID(c *gin.Context, what string) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || id == 0 {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("Invalid "+what+" ID"))
		return 0, false
	}
	return uint(id), true
}

// @Summary List allergies
// @Tags Allergies
// @Produce json
// @Security BearerAuth
// @Success 200 {array} domain.Allergy
// @Router /allergies [get]
func (ctrl *AllergyController) GetAllergies(c *gin.Context) {
	allergies, err := ctrl.service.FindAll()
	if err != nil {
		respondError(c, err, "Failed to retrieve allergies")
		return
	}
	response.RespondWithSuccess(c, http.StatusOK, allergies)
}

// @Summary Get an allergy
// @Tags Allergies
// @Produce json
// @Security BearerAuth
// @Param id path int true "Allergy ID"
// @Success 200 {object} domain.Allergy
// @Router /allergies/{id} [get]
func (ctrl *AllergyController) GetAllergy(c *gin.Context) {
	id, ok := parseID(c, "allergy")
	if !ok {
		return
	}
	allergy, err := ctrl.service.FindByID(id)
	if err != nil {
		respondError(c, err, "Failed to retrieve allergy")
		return
	}
	response.RespondWithSuccess(c, http.StatusOK, allergy)
}

// @Summary List allergies of one severity
// @Tags Allergies
// @Produce json
// @Security BearerAuth
// @Param severity query string true "mild, moderate, severe or fatal"
// @Success 200 {array} domain.Allergy
// @Router /allergies/severity [get]
func (ctrl *AllergyController) GetAllergiesBySeverity(c *gin.Context) {
	severity := c.Query("severity")
	if severity == "" {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("severity query parameter is required"))
		return
	}
	allergies, err := ctrl.service.FindBySeverity(domain.AllergySeverity(severity))
	if err != nil {
		respondError(c, err, "Failed to retrieve allergies")
		return
	}
	response.RespondWithSuccess(c, http.StatusOK, allergies)
}

// @Summary Get allergies for pet
// @Description Get all allergies for a specific pet
// @Tags Allergies
// @Produce json
// @Security BearerAuth
// @Param id path int true "Pet ID"
// @Success 200 {array} domain.Allergy
// @Router /pets/{id}/allergies [get]
func (ctrl *AllergyController) GetAllergiesByPet(c *gin.Context) {
	petID, ok := parseID(c, "pet")
	if !ok {
		return
	}
	allergies, err := ctrl.service.FindByPetID(petID)
	if err != nil {
		respondError(c, err, "Failed to retrieve allergies")
		return
	}
	response.RespondWithSuccess(c, http.StatusOK, allergies)
}

// @Summary Get active allergies for pet
// @Description Get all active allergies for a specific pet
// @Tags Allergies
// @Produce json
// @Security BearerAuth
// @Param id path int true "Pet ID"
// @Success 200 {array} domain.Allergy
// @Router /pets/{id}/allergies/active [get]
func (ctrl *AllergyController) GetActiveAllergiesByPet(c *gin.Context) {
	petID, ok := parseID(c, "pet")
	if !ok {
		return
	}
	allergies, err := ctrl.service.FindActiveByPetID(petID)
	if err != nil {
		respondError(c, err, "Failed to retrieve active allergies")
		return
	}
	response.RespondWithSuccess(c, http.StatusOK, allergies)
}

// @Summary Create allergy
// @Description Create a new allergy record
// @Tags Allergies
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param allergy body domain.Allergy true "Allergy data"
// @Success 201 {object} domain.Allergy
// @Router /allergies [post]
func (ctrl *AllergyController) CreateAllergy(c *gin.Context) {
	var allergy domain.Allergy
	if err := c.ShouldBindJSON(&allergy); err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError(err.Error()))
		return
	}
	if err := ctrl.service.Create(&allergy); err != nil {
		respondError(c, err, "Failed to create allergy")
		return
	}
	response.RespondWithCreated(c, allergy)
}

// @Summary Update allergy
// @Description Update an existing allergy record
// @Tags Allergies
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Allergy ID"
// @Param allergy body domain.Allergy true "Allergy data"
// @Success 200 {object} domain.Allergy
// @Router /allergies/{id} [put]
func (ctrl *AllergyController) UpdateAllergy(c *gin.Context) {
	id, ok := parseID(c, "allergy")
	if !ok {
		return
	}
	var allergy domain.Allergy
	if err := c.ShouldBindJSON(&allergy); err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError(err.Error()))
		return
	}
	allergy.AllergyID = id
	if err := ctrl.service.Update(&allergy); err != nil {
		respondError(c, err, "Failed to update allergy")
		return
	}
	response.RespondWithSuccess(c, http.StatusOK, allergy)
}

// @Summary Mark an allergy inactive (resolved)
// @Tags Allergies
// @Produce json
// @Security BearerAuth
// @Param id path int true "Allergy ID"
// @Success 200 {object} domain.Allergy
// @Router /allergies/{id}/deactivate [patch]
func (ctrl *AllergyController) DeactivateAllergy(c *gin.Context) {
	ctrl.setActive(c, false)
}

// @Summary Mark an allergy active again
// @Tags Allergies
// @Produce json
// @Security BearerAuth
// @Param id path int true "Allergy ID"
// @Success 200 {object} domain.Allergy
// @Router /allergies/{id}/reactivate [patch]
func (ctrl *AllergyController) ReactivateAllergy(c *gin.Context) {
	ctrl.setActive(c, true)
}

func (ctrl *AllergyController) setActive(c *gin.Context, active bool) {
	id, ok := parseID(c, "allergy")
	if !ok {
		return
	}
	allergy, err := ctrl.service.SetActive(id, active)
	if err != nil {
		respondError(c, err, "Failed to update allergy")
		return
	}
	response.RespondWithSuccess(c, http.StatusOK, allergy)
}

// @Summary Delete allergy
// @Description Delete an allergy record by ID
// @Tags Allergies
// @Security BearerAuth
// @Param id path int true "Allergy ID"
// @Success 204
// @Router /allergies/{id} [delete]
func (ctrl *AllergyController) DeleteAllergy(c *gin.Context) {
	id, ok := parseID(c, "allergy")
	if !ok {
		return
	}
	if err := ctrl.service.Delete(id); err != nil {
		respondError(c, err, "Failed to delete allergy")
		return
	}
	c.Status(http.StatusNoContent)
}
