package controllers

import (
	"github.com/gin-gonic/gin"

	"github.com/vet-go/medical-service/application"
	"github.com/vet-go/medical-service/domain"
	"github.com/vet-go/shared/response"
)

type TreatmentController struct {
	service *application.TreatmentService
}

func NewTreatmentController(service *application.TreatmentService) *TreatmentController {
	return &TreatmentController{service: service}
}

// @Summary List treatments
// @Tags Treatments
// @Produce json
// @Security BearerAuth
// @Success 200 {array} domain.Treatment
// @Router /treatments [get]
func (ctrl *TreatmentController) List(c *gin.Context) {
	treatments, err := ctrl.service.FindAll()
	if err != nil {
		respondError(c, err, "Failed to list treatments")
		return
	}
	respondOK(c, treatments)
}

// @Summary Get a treatment
// @Tags Treatments
// @Produce json
// @Security BearerAuth
// @Param id path int true "Treatment ID"
// @Success 200 {object} domain.Treatment
// @Router /treatments/{id} [get]
func (ctrl *TreatmentController) Get(c *gin.Context) {
	id, ok := parseID(c, "id", "treatment")
	if !ok {
		return
	}
	treatment, err := ctrl.service.FindByID(id)
	if err != nil {
		respondError(c, err, "Failed to get treatment")
		return
	}
	respondOK(c, treatment)
}

// @Summary Create a treatment on a medical record
// @Tags Treatments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param treatment body domain.Treatment true "Treatment"
// @Success 201 {object} domain.Treatment
// @Router /treatments [post]
func (ctrl *TreatmentController) Create(c *gin.Context) {
	var treatment domain.Treatment
	if !bindJSON(c, &treatment) {
		return
	}
	if err := ctrl.service.Create(&treatment); err != nil {
		respondError(c, err, "Failed to create treatment")
		return
	}
	response.RespondWithCreated(c, treatment)
}

// @Summary Update a treatment
// @Tags Treatments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Treatment ID"
// @Param treatment body domain.Treatment true "Treatment"
// @Success 200 {object} domain.Treatment
// @Router /treatments/{id} [put]
func (ctrl *TreatmentController) Update(c *gin.Context) {
	id, ok := parseID(c, "id", "treatment")
	if !ok {
		return
	}
	var treatment domain.Treatment
	if !bindJSON(c, &treatment) {
		return
	}
	treatment.ID = id
	if err := ctrl.service.Update(&treatment); err != nil {
		respondError(c, err, "Failed to update treatment")
		return
	}
	respondOK(c, treatment)
}

// @Summary Delete a treatment
// @Tags Treatments
// @Security BearerAuth
// @Param id path int true "Treatment ID"
// @Success 204
// @Router /treatments/{id} [delete]
func (ctrl *TreatmentController) Delete(c *gin.Context) {
	id, ok := parseID(c, "id", "treatment")
	if !ok {
		return
	}
	if err := ctrl.service.Delete(id); err != nil {
		respondError(c, err, "Failed to delete treatment")
		return
	}
	response.RespondWithNoContent(c)
}
