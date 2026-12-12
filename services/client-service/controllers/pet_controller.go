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

type PetController struct {
	service *application.PetService
}

func NewPetController(service *application.PetService) *PetController {
	return &PetController{service: service}
}

// @Summary List all pets
// @Description Get a list of all pets
// @Tags Pets
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {array} domain.Pet
// @Router /pets [get]
func (ctrl *PetController) ListPets(c *gin.Context) {
	pets, err := ctrl.service.FindAll()
	if err != nil {
		logrus.WithError(err).Error("Failed to list pets")
		response.RespondWithAppError(c, sharedErrors.NewInternalError("Failed to list pets"))
		return
	}

	response.RespondWithSuccess(c, http.StatusOK, pets)
}

// @Summary Get pet by ID
// @Description Get a single pet by ID
// @Tags Pets
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Pet ID"
// @Success 200 {object} domain.Pet
// @Router /pets/{id} [get]
func (ctrl *PetController) GetPet(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("Invalid pet ID"))
		return
	}

	pet, err := ctrl.service.FindByID(uint(id))
	if err != nil {
		respondError(c, err, "Failed to get pet")
		return
	}

	response.RespondWithSuccess(c, http.StatusOK, pet)
}

// @Summary Get pets by client
// @Description Get all pets belonging to a specific client
// @Tags Pets
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param clientId path int true "Client ID"
// @Success 200 {array} domain.Pet
// @Router /clients/{clientId}/pets [get]
func (ctrl *PetController) GetPetsByClient(c *gin.Context) {
	clientIDParam := c.Param("id")
	clientID, err := strconv.ParseUint(clientIDParam, 10, 32)
	if err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("Invalid client ID"))
		return
	}

	pets, err := ctrl.service.FindByClientID(uint(clientID))
	if err != nil {
		respondError(c, err, "Failed to retrieve pets")
		return
	}

	response.RespondWithSuccess(c, http.StatusOK, pets)
}

// @Summary Create pet
// @Description Create a new pet
// @Tags Pets
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param pet body domain.Pet true "Pet data"
// @Success 201 {object} domain.Pet
// @Router /pets [post]
func (ctrl *PetController) CreatePet(c *gin.Context) {
	var pet domain.Pet
	if err := c.ShouldBindJSON(&pet); err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError(err.Error()))
		return
	}

	if err := ctrl.service.Create(&pet); err != nil {
		respondError(c, err, "Failed to create pet")
		return
	}

	response.RespondWithCreated(c, pet)
}

// @Summary Update pet
// @Description Update an existing pet
// @Tags Pets
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Pet ID"
// @Param pet body domain.Pet true "Pet data"
// @Success 200 {object} domain.Pet
// @Router /pets/{id} [put]
func (ctrl *PetController) UpdatePet(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("Invalid pet ID"))
		return
	}

	var pet domain.Pet
	if err := c.ShouldBindJSON(&pet); err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError(err.Error()))
		return
	}

	pet.PetID = uint(id)
	if err := ctrl.service.Update(&pet); err != nil {
		respondError(c, err, "Failed to update pet")
		return
	}

	response.RespondWithSuccess(c, http.StatusOK, pet)
}

// @Summary Delete pet
// @Description Delete a pet and its allergies. Its appointments, medical history and unpaid invoices are then deleted by the other services. Refused with 409 if any of its invoices has payments.
// @Tags Pets
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Pet ID"
// @Success 204
// @Failure 404 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Failure 502 {object} map[string]interface{}
// @Router /pets/{id} [delete]
func (ctrl *PetController) DeletePet(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("Invalid pet ID"))
		return
	}

	if err := ctrl.service.Delete(uint(id), c.GetHeader("Authorization")); err != nil {
		respondError(c, err, "Failed to delete pet")
		return
	}

	c.Status(http.StatusNoContent)
}
