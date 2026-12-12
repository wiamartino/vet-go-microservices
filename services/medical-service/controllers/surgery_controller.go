package controllers

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/vet-go/medical-service/application"
	"github.com/vet-go/medical-service/domain"
	sharedErrors "github.com/vet-go/shared/errors"
	"github.com/vet-go/shared/response"
)

type SurgeryController struct {
	service *application.SurgeryService
}

func NewSurgeryController(service *application.SurgeryService) *SurgeryController {
	return &SurgeryController{service: service}
}

// @Summary List surgeries
// @Tags Surgeries
// @Produce json
// @Security BearerAuth
// @Success 200 {array} domain.Surgery
// @Router /surgeries [get]
func (ctrl *SurgeryController) List(c *gin.Context) {
	surgeries, err := ctrl.service.FindAll()
	if err != nil {
		respondError(c, err, "Failed to list surgeries")
		return
	}
	respondOK(c, surgeries)
}

// @Summary Get a surgery
// @Tags Surgeries
// @Produce json
// @Security BearerAuth
// @Param id path int true "Surgery ID"
// @Success 200 {object} domain.Surgery
// @Router /surgeries/{id} [get]
func (ctrl *SurgeryController) Get(c *gin.Context) {
	id, ok := parseID(c, "id", "surgery")
	if !ok {
		return
	}
	surgery, err := ctrl.service.FindByID(id)
	if err != nil {
		respondError(c, err, "Failed to get surgery")
		return
	}
	respondOK(c, surgery)
}

// @Summary List a pet's surgeries
// @Tags Surgeries
// @Produce json
// @Security BearerAuth
// @Param id path int true "Pet ID"
// @Success 200 {array} domain.Surgery
// @Router /pets/{id}/surgeries [get]
func (ctrl *SurgeryController) ListByPet(c *gin.Context) {
	petID, ok := parseID(c, "id", "pet")
	if !ok {
		return
	}
	surgeries, err := ctrl.service.FindByPetID(petID)
	if err != nil {
		respondError(c, err, "Failed to list surgeries")
		return
	}
	respondOK(c, surgeries)
}

// @Summary List surgeries in a status
// @Tags Surgeries
// @Produce json
// @Security BearerAuth
// @Param status query string true "scheduled, in_progress, completed or cancelled"
// @Success 200 {array} domain.Surgery
// @Router /surgeries/status [get]
func (ctrl *SurgeryController) ListByStatus(c *gin.Context) {
	status := c.Query("status")
	if status == "" {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("status query parameter is required"))
		return
	}
	surgeries, err := ctrl.service.FindByStatus(domain.SurgeryStatus(status))
	if err != nil {
		respondError(c, err, "Failed to list surgeries")
		return
	}
	respondOK(c, surgeries)
}

// @Summary List surgeries scheduled between two dates (inclusive)
// @Tags Surgeries
// @Produce json
// @Security BearerAuth
// @Param start_date query string true "YYYY-MM-DD"
// @Param end_date query string true "YYYY-MM-DD"
// @Success 200 {array} domain.Surgery
// @Router /surgeries/scheduled [get]
func (ctrl *SurgeryController) ListScheduled(c *gin.Context) {
	start, err := time.Parse("2006-01-02", c.Query("start_date"))
	if err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("start_date is required, as YYYY-MM-DD"))
		return
	}
	end, err := time.Parse("2006-01-02", c.Query("end_date"))
	if err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("end_date is required, as YYYY-MM-DD"))
		return
	}
	surgeries, err := ctrl.service.FindScheduled(start, end)
	if err != nil {
		respondError(c, err, "Failed to list scheduled surgeries")
		return
	}
	respondOK(c, surgeries)
}

// @Summary Schedule a surgery
// @Description The surgery is created as scheduled; any status sent is ignored.
// @Tags Surgeries
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param surgery body domain.Surgery true "Surgery"
// @Success 201 {object} domain.Surgery
// @Router /surgeries [post]
func (ctrl *SurgeryController) Create(c *gin.Context) {
	var surgery domain.Surgery
	if !bindJSON(c, &surgery) {
		return
	}
	if err := ctrl.service.Create(&surgery, c.GetHeader("Authorization")); err != nil {
		respondError(c, err, "Failed to create surgery")
		return
	}
	response.RespondWithCreated(c, surgery)
}

// @Summary Update a surgery
// @Description Status and actual_date are kept; use /start, /complete or /cancel.
// @Tags Surgeries
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Surgery ID"
// @Param surgery body domain.Surgery true "Surgery"
// @Success 200 {object} domain.Surgery
// @Router /surgeries/{id} [put]
func (ctrl *SurgeryController) Update(c *gin.Context) {
	id, ok := parseID(c, "id", "surgery")
	if !ok {
		return
	}
	var surgery domain.Surgery
	if !bindJSON(c, &surgery) {
		return
	}
	surgery.ID = id
	if err := ctrl.service.Update(&surgery, c.GetHeader("Authorization")); err != nil {
		respondError(c, err, "Failed to update surgery")
		return
	}
	respondOK(c, surgery)
}

// @Summary Start a scheduled surgery
// @Tags Surgeries
// @Produce json
// @Security BearerAuth
// @Param id path int true "Surgery ID"
// @Success 200 {object} domain.Surgery
// @Router /surgeries/{id}/start [patch]
func (ctrl *SurgeryController) Start(c *gin.Context) {
	id, ok := parseID(c, "id", "surgery")
	if !ok {
		return
	}
	surgery, err := ctrl.service.Start(id)
	if err != nil {
		respondError(c, err, "Failed to start surgery")
		return
	}
	respondOK(c, surgery)
}

type completeSurgeryRequest struct {
	PostOpCare    string `json:"post_op_care"`
	Complications string `json:"complications"`
}

// @Summary Complete a scheduled or in-progress surgery
// @Tags Surgeries
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Surgery ID"
// @Param body body completeSurgeryRequest false "Post-op care and complications"
// @Success 200 {object} domain.Surgery
// @Router /surgeries/{id}/complete [patch]
func (ctrl *SurgeryController) Complete(c *gin.Context) {
	id, ok := parseID(c, "id", "surgery")
	if !ok {
		return
	}
	var req completeSurgeryRequest
	// The body is optional: an empty one completes without notes.
	if c.Request.ContentLength != 0 && !bindJSON(c, &req) {
		return
	}
	surgery, err := ctrl.service.Complete(id, req.PostOpCare, req.Complications)
	if err != nil {
		respondError(c, err, "Failed to complete surgery")
		return
	}
	respondOK(c, surgery)
}

// @Summary Cancel a surgery that hasn't been completed
// @Tags Surgeries
// @Produce json
// @Security BearerAuth
// @Param id path int true "Surgery ID"
// @Success 200 {object} domain.Surgery
// @Router /surgeries/{id}/cancel [patch]
func (ctrl *SurgeryController) Cancel(c *gin.Context) {
	id, ok := parseID(c, "id", "surgery")
	if !ok {
		return
	}
	surgery, err := ctrl.service.Cancel(id)
	if err != nil {
		respondError(c, err, "Failed to cancel surgery")
		return
	}
	respondOK(c, surgery)
}

// @Summary Delete a surgery
// @Tags Surgeries
// @Security BearerAuth
// @Param id path int true "Surgery ID"
// @Success 204
// @Router /surgeries/{id} [delete]
func (ctrl *SurgeryController) Delete(c *gin.Context) {
	id, ok := parseID(c, "id", "surgery")
	if !ok {
		return
	}
	if err := ctrl.service.Delete(id); err != nil {
		respondError(c, err, "Failed to delete surgery")
		return
	}
	response.RespondWithNoContent(c)
}
