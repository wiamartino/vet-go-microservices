package controllers

import (
	"github.com/gin-gonic/gin"

	"github.com/vet-go/medical-service/application"
	"github.com/vet-go/medical-service/domain"
	"github.com/vet-go/shared/response"
)

type MedicalRecordController struct {
	service *application.MedicalRecordService
}

func NewMedicalRecordController(service *application.MedicalRecordService) *MedicalRecordController {
	return &MedicalRecordController{service: service}
}

// @Summary List medical records
// @Tags Medical Records
// @Produce json
// @Security BearerAuth
// @Success 200 {array} domain.MedicalRecord
// @Router /medical-records [get]
func (ctrl *MedicalRecordController) ListRecords(c *gin.Context) {
	records, err := ctrl.service.FindAll()
	if err != nil {
		respondError(c, err, "Failed to list medical records")
		return
	}
	respondOK(c, records)
}

// @Summary Get a medical record with its treatments, medications, vaccinations and surgeries
// @Tags Medical Records
// @Produce json
// @Security BearerAuth
// @Param id path int true "Medical record ID"
// @Success 200 {object} domain.MedicalRecord
// @Router /medical-records/{id} [get]
func (ctrl *MedicalRecordController) GetRecord(c *gin.Context) {
	id, ok := parseID(c, "id", "medical record")
	if !ok {
		return
	}
	record, err := ctrl.service.FindByID(id)
	if err != nil {
		respondError(c, err, "Failed to get medical record")
		return
	}
	respondOK(c, record)
}

// @Summary List a pet's medical records
// @Tags Medical Records
// @Produce json
// @Security BearerAuth
// @Param id path int true "Pet ID"
// @Success 200 {array} domain.MedicalRecord
// @Router /pets/{id}/medical-records [get]
func (ctrl *MedicalRecordController) GetRecordsByPet(c *gin.Context) {
	petID, ok := parseID(c, "id", "pet")
	if !ok {
		return
	}
	records, err := ctrl.service.FindByPetID(petID)
	if err != nil {
		respondError(c, err, "Failed to list medical records")
		return
	}
	respondOK(c, records)
}

// @Summary Create a medical record
// @Tags Medical Records
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param record body domain.MedicalRecord true "Medical record"
// @Success 201 {object} domain.MedicalRecord
// @Router /medical-records [post]
func (ctrl *MedicalRecordController) CreateRecord(c *gin.Context) {
	var record domain.MedicalRecord
	if !bindJSON(c, &record) {
		return
	}
	if err := ctrl.service.Create(&record, c.GetHeader("Authorization")); err != nil {
		respondError(c, err, "Failed to create medical record")
		return
	}
	response.RespondWithCreated(c, record)
}

// @Summary Update a medical record
// @Tags Medical Records
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Medical record ID"
// @Param record body domain.MedicalRecord true "Medical record"
// @Success 200 {object} domain.MedicalRecord
// @Router /medical-records/{id} [put]
func (ctrl *MedicalRecordController) UpdateRecord(c *gin.Context) {
	id, ok := parseID(c, "id", "medical record")
	if !ok {
		return
	}
	var record domain.MedicalRecord
	if !bindJSON(c, &record) {
		return
	}
	record.ID = id
	if err := ctrl.service.Update(&record, c.GetHeader("Authorization")); err != nil {
		respondError(c, err, "Failed to update medical record")
		return
	}
	respondOK(c, record)
}

// @Summary Delete a medical record, its treatments and medications
// @Description Vaccinations and surgeries linked to the record are kept and unlinked.
// @Tags Medical Records
// @Security BearerAuth
// @Param id path int true "Medical record ID"
// @Success 204
// @Router /medical-records/{id} [delete]
func (ctrl *MedicalRecordController) DeleteRecord(c *gin.Context) {
	id, ok := parseID(c, "id", "medical record")
	if !ok {
		return
	}
	if err := ctrl.service.Delete(id); err != nil {
		respondError(c, err, "Failed to delete medical record")
		return
	}
	response.RespondWithNoContent(c)
}
