package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"github.com/vet-go/medical-service/application"
	"github.com/vet-go/medical-service/domain"
	sharedErrors "github.com/vet-go/shared/errors"
	"github.com/vet-go/shared/response"
)

type MedicalRecordController struct {
	service *application.MedicalRecordService
}

func NewMedicalRecordController(service *application.MedicalRecordService) *MedicalRecordController {
	return &MedicalRecordController{service: service}
}

func (ctrl *MedicalRecordController) ListRecords(c *gin.Context) {
	records, err := ctrl.service.FindAll()
	if err != nil {
		logrus.WithError(err).Error("Failed to list medical records")
		response.RespondWithAppError(c, sharedErrors.NewInternalError("Failed to list medical records"))
		return
	}
	response.RespondWithSuccess(c, http.StatusOK, records)
}

func (ctrl *MedicalRecordController) GetRecord(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	record, err := ctrl.service.FindByID(uint(id))
	if err != nil {
		response.RespondWithAppError(c, sharedErrors.NewNotFoundError("Medical record not found"))
		return
	}
	response.RespondWithSuccess(c, http.StatusOK, record)
}

func (ctrl *MedicalRecordController) GetRecordsByPet(c *gin.Context) {
	petID, _ := strconv.ParseUint(c.Param("petId"), 10, 32)
	records, err := ctrl.service.FindByPetID(uint(petID))
	if err != nil {
		response.RespondWithAppError(c, sharedErrors.NewInternalError("Failed to retrieve records"))
		return
	}
	response.RespondWithSuccess(c, http.StatusOK, records)
}

func (ctrl *MedicalRecordController) CreateRecord(c *gin.Context) {
	var record domain.MedicalRecord
	if err := c.ShouldBindJSON(&record); err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError(err.Error()))
		return
	}
	if err := ctrl.service.Create(&record); err != nil {
		response.RespondWithAppError(c, sharedErrors.NewInternalError(err.Error()))
		return
	}
	response.RespondWithCreated(c, record)
}

func (ctrl *MedicalRecordController) UpdateRecord(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var record domain.MedicalRecord
	if err := c.ShouldBindJSON(&record); err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError(err.Error()))
		return
	}
	record.ID = uint(id)
	if err := ctrl.service.Update(&record); err != nil {
		response.RespondWithAppError(c, sharedErrors.NewInternalError(err.Error()))
		return
	}
	response.RespondWithSuccess(c, http.StatusOK, record)
}

func (ctrl *MedicalRecordController) DeleteRecord(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := ctrl.service.Delete(uint(id)); err != nil {
		response.RespondWithAppError(c, sharedErrors.NewNotFoundError("Medical record not found"))
		return
	}
	c.Status(http.StatusNoContent)
}
