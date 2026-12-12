package controllers

import (
	"github.com/gin-gonic/gin"

	"github.com/vet-go/medical-service/application"
	"github.com/vet-go/medical-service/domain"
	"github.com/vet-go/shared/response"
)

type MedicationController struct {
	service *application.MedicationService
}

func NewMedicationController(service *application.MedicationService) *MedicationController {
	return &MedicationController{service: service}
}

// @Summary List medications
// @Tags Medications
// @Produce json
// @Security BearerAuth
// @Success 200 {array} domain.Medication
// @Router /medications [get]
func (ctrl *MedicationController) List(c *gin.Context) {
	medications, err := ctrl.service.FindAll()
	if err != nil {
		respondError(c, err, "Failed to list medications")
		return
	}
	respondOK(c, medications)
}

// @Summary Get a medication
// @Tags Medications
// @Produce json
// @Security BearerAuth
// @Param id path int true "Medication ID"
// @Success 200 {object} domain.Medication
// @Router /medications/{id} [get]
func (ctrl *MedicationController) Get(c *gin.Context) {
	id, ok := parseID(c, "id", "medication")
	if !ok {
		return
	}
	medication, err := ctrl.service.FindByID(id)
	if err != nil {
		respondError(c, err, "Failed to get medication")
		return
	}
	respondOK(c, medication)
}

// @Summary Create a medication prescribed on a medical record
// @Tags Medications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param medication body domain.Medication true "Medication"
// @Success 201 {object} domain.Medication
// @Router /medications [post]
func (ctrl *MedicationController) Create(c *gin.Context) {
	var medication domain.Medication
	if !bindJSON(c, &medication) {
		return
	}
	if err := ctrl.service.Create(&medication); err != nil {
		respondError(c, err, "Failed to create medication")
		return
	}
	response.RespondWithCreated(c, medication)
}

// @Summary Update a medication
// @Tags Medications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Medication ID"
// @Param medication body domain.Medication true "Medication"
// @Success 200 {object} domain.Medication
// @Router /medications/{id} [put]
func (ctrl *MedicationController) Update(c *gin.Context) {
	id, ok := parseID(c, "id", "medication")
	if !ok {
		return
	}
	var medication domain.Medication
	if !bindJSON(c, &medication) {
		return
	}
	medication.ID = id
	if err := ctrl.service.Update(&medication); err != nil {
		respondError(c, err, "Failed to update medication")
		return
	}
	respondOK(c, medication)
}

// @Summary Delete a medication
// @Tags Medications
// @Security BearerAuth
// @Param id path int true "Medication ID"
// @Success 204
// @Router /medications/{id} [delete]
func (ctrl *MedicationController) Delete(c *gin.Context) {
	id, ok := parseID(c, "id", "medication")
	if !ok {
		return
	}
	if err := ctrl.service.Delete(id); err != nil {
		respondError(c, err, "Failed to delete medication")
		return
	}
	response.RespondWithNoContent(c)
}
