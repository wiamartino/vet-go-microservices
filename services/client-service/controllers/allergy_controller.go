package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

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

// @Summary Get allergies for pet
// @Description Get all allergies for a specific pet
// @Tags Allergies
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param petId path int true "Pet ID"
// @Success 200 {array} domain.Allergy
// @Router /pets/{petId}/allergies [get]
func (ctrl *AllergyController) GetAllergiesByPet(c *gin.Context) {
	petIDParam := c.Param("id")
	petID, err := strconv.ParseUint(petIDParam, 10, 32)
	if err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("Invalid pet ID"))
		return
	}

	allergies, err := ctrl.service.FindByPetID(uint(petID))
	if err != nil {
		logrus.WithError(err).Errorf("Failed to find allergies for pet %d", petID)
		response.RespondWithAppError(c, sharedErrors.NewInternalError("Failed to retrieve allergies"))
		return
	}

	response.RespondWithSuccess(c, http.StatusOK, allergies)
}

// @Summary Get active allergies for pet
// @Description Get all active allergies for a specific pet
// @Tags Allergies
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param petId path int true "Pet ID"
// @Success 200 {array} domain.Allergy
// @Router /pets/{petId}/allergies/active [get]
func (ctrl *AllergyController) GetActiveAllergiesByPet(c *gin.Context) {
	petIDParam := c.Param("id")
	petID, err := strconv.ParseUint(petIDParam, 10, 32)
	if err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("Invalid pet ID"))
		return
	}

	allergies, err := ctrl.service.FindActiveByPetID(uint(petID))
	if err != nil {
		logrus.WithError(err).Errorf("Failed to find active allergies for pet %d", petID)
		response.RespondWithAppError(c, sharedErrors.NewInternalError("Failed to retrieve active allergies"))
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
		logrus.WithError(err).Error("Failed to create allergy")
		response.RespondWithAppError(c, sharedErrors.NewInternalError(err.Error()))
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
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("Invalid allergy ID"))
		return
	}

	var allergy domain.Allergy
	if err := c.ShouldBindJSON(&allergy); err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError(err.Error()))
		return
	}

	allergy.AllergyID = uint(id)
	if err := ctrl.service.Update(&allergy); err != nil {
		logrus.WithError(err).Errorf("Failed to update allergy with ID %d", id)
		response.RespondWithAppError(c, sharedErrors.NewInternalError(err.Error()))
		return
	}

	response.RespondWithSuccess(c, http.StatusOK, allergy)
}

// @Summary Delete allergy
// @Description Delete an allergy record by ID
// @Tags Allergies
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Allergy ID"
// @Success 204
// @Router /allergies/{id} [delete]
func (ctrl *AllergyController) DeleteAllergy(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("Invalid allergy ID"))
		return
	}

	if err := ctrl.service.Delete(uint(id)); err != nil {
		logrus.WithError(err).Errorf("Failed to delete allergy with ID %d", id)
		response.RespondWithAppError(c, sharedErrors.NewNotFoundError("Allergy not found"))
		return
	}

	c.Status(http.StatusNoContent)
}
