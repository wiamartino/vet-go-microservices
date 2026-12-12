package controllers

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/vet-go/medical-service/application"
	"github.com/vet-go/medical-service/domain"
	sharedErrors "github.com/vet-go/shared/errors"
	"github.com/vet-go/shared/response"
)

type VaccinationController struct {
	service *application.VaccinationService
}

func NewVaccinationController(service *application.VaccinationService) *VaccinationController {
	return &VaccinationController{service: service}
}

// @Summary List vaccinations
// @Tags Vaccinations
// @Produce json
// @Security BearerAuth
// @Success 200 {array} domain.Vaccination
// @Router /vaccinations [get]
func (ctrl *VaccinationController) List(c *gin.Context) {
	vaccinations, err := ctrl.service.FindAll()
	if err != nil {
		respondError(c, err, "Failed to list vaccinations")
		return
	}
	respondOK(c, vaccinations)
}

// @Summary Get a vaccination
// @Tags Vaccinations
// @Produce json
// @Security BearerAuth
// @Param id path int true "Vaccination ID"
// @Success 200 {object} domain.Vaccination
// @Router /vaccinations/{id} [get]
func (ctrl *VaccinationController) Get(c *gin.Context) {
	id, ok := parseID(c, "id", "vaccination")
	if !ok {
		return
	}
	vaccination, err := ctrl.service.FindByID(id)
	if err != nil {
		respondError(c, err, "Failed to get vaccination")
		return
	}
	respondOK(c, vaccination)
}

// @Summary List a pet's vaccinations
// @Tags Vaccinations
// @Produce json
// @Security BearerAuth
// @Param id path int true "Pet ID"
// @Success 200 {array} domain.Vaccination
// @Router /pets/{id}/vaccinations [get]
func (ctrl *VaccinationController) ListByPet(c *gin.Context) {
	petID, ok := parseID(c, "id", "pet")
	if !ok {
		return
	}
	vaccinations, err := ctrl.service.FindByPetID(petID)
	if err != nil {
		respondError(c, err, "Failed to list vaccinations")
		return
	}
	respondOK(c, vaccinations)
}

// @Summary List scheduled vaccinations due soon (overdue included)
// @Tags Vaccinations
// @Produce json
// @Security BearerAuth
// @Param days query int false "Days ahead to look (default 30)"
// @Success 200 {array} domain.Vaccination
// @Router /vaccinations/due [get]
func (ctrl *VaccinationController) ListDue(c *gin.Context) {
	days := 30
	if raw := c.Query("days"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			response.RespondWithAppError(c, sharedErrors.NewBadRequestError("days must be a whole number"))
			return
		}
		days = parsed
	}
	vaccinations, err := ctrl.service.FindDue(days)
	if err != nil {
		respondError(c, err, "Failed to list due vaccinations")
		return
	}
	respondOK(c, vaccinations)
}

// @Summary List scheduled vaccinations past their due date
// @Tags Vaccinations
// @Produce json
// @Security BearerAuth
// @Success 200 {array} domain.Vaccination
// @Router /vaccinations/overdue [get]
func (ctrl *VaccinationController) ListOverdue(c *gin.Context) {
	vaccinations, err := ctrl.service.FindOverdue()
	if err != nil {
		respondError(c, err, "Failed to list overdue vaccinations")
		return
	}
	respondOK(c, vaccinations)
}

// @Summary Schedule a vaccination
// @Description The vaccination is created as scheduled; any status sent is ignored.
// @Tags Vaccinations
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param vaccination body domain.Vaccination true "Vaccination"
// @Success 201 {object} domain.Vaccination
// @Router /vaccinations [post]
func (ctrl *VaccinationController) Create(c *gin.Context) {
	var vaccination domain.Vaccination
	if !bindJSON(c, &vaccination) {
		return
	}
	if err := ctrl.service.Create(&vaccination, c.GetHeader("Authorization")); err != nil {
		respondError(c, err, "Failed to create vaccination")
		return
	}
	response.RespondWithCreated(c, vaccination)
}

// @Summary Update a vaccination
// @Description Status, date_administered and side_effects are kept; use /complete or /cancel.
// @Tags Vaccinations
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Vaccination ID"
// @Param vaccination body domain.Vaccination true "Vaccination"
// @Success 200 {object} domain.Vaccination
// @Router /vaccinations/{id} [put]
func (ctrl *VaccinationController) Update(c *gin.Context) {
	id, ok := parseID(c, "id", "vaccination")
	if !ok {
		return
	}
	var vaccination domain.Vaccination
	if !bindJSON(c, &vaccination) {
		return
	}
	vaccination.ID = id
	if err := ctrl.service.Update(&vaccination, c.GetHeader("Authorization")); err != nil {
		respondError(c, err, "Failed to update vaccination")
		return
	}
	respondOK(c, vaccination)
}

type completeVaccinationRequest struct {
	VeterinarianID uint   `json:"veterinarian_id" binding:"required"`
	SideEffects    string `json:"side_effects"`
}

// @Summary Mark a scheduled vaccination as given
// @Tags Vaccinations
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Vaccination ID"
// @Param body body completeVaccinationRequest true "Who gave it and any side effects"
// @Success 200 {object} domain.Vaccination
// @Router /vaccinations/{id}/complete [patch]
func (ctrl *VaccinationController) Complete(c *gin.Context) {
	id, ok := parseID(c, "id", "vaccination")
	if !ok {
		return
	}
	var req completeVaccinationRequest
	if !bindJSON(c, &req) {
		return
	}
	vaccination, err := ctrl.service.Complete(id, req.VeterinarianID, req.SideEffects, c.GetHeader("Authorization"))
	if err != nil {
		respondError(c, err, "Failed to complete vaccination")
		return
	}
	respondOK(c, vaccination)
}

// @Summary Cancel a scheduled vaccination
// @Tags Vaccinations
// @Produce json
// @Security BearerAuth
// @Param id path int true "Vaccination ID"
// @Success 200 {object} domain.Vaccination
// @Router /vaccinations/{id}/cancel [patch]
func (ctrl *VaccinationController) Cancel(c *gin.Context) {
	id, ok := parseID(c, "id", "vaccination")
	if !ok {
		return
	}
	vaccination, err := ctrl.service.Cancel(id)
	if err != nil {
		respondError(c, err, "Failed to cancel vaccination")
		return
	}
	respondOK(c, vaccination)
}

// @Summary Delete a vaccination
// @Tags Vaccinations
// @Security BearerAuth
// @Param id path int true "Vaccination ID"
// @Success 204
// @Router /vaccinations/{id} [delete]
func (ctrl *VaccinationController) Delete(c *gin.Context) {
	id, ok := parseID(c, "id", "vaccination")
	if !ok {
		return
	}
	if err := ctrl.service.Delete(id); err != nil {
		respondError(c, err, "Failed to delete vaccination")
		return
	}
	response.RespondWithNoContent(c)
}
