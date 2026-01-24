package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/vet-go/client-service/application"
	"github.com/vet-go/client-service/domain"
	"github.com/vet-go/shared/errors"
	"github.com/vet-go/shared/response"
)

// ClientController handles client endpoints
type ClientController struct {
	service *application.ClientService
}

// NewClientController creates a new client controller
func NewClientController(service *application.ClientService) *ClientController {
	return &ClientController{service: service}
}

// GetAll returns all clients
func (ctrl *ClientController) GetAll(c *gin.Context) {
	clients, err := ctrl.service.FindAll()
	if err != nil {
		logrus.WithError(err).Error("Failed to get clients")
		response.RespondWithAppError(c, errors.NewInternalError("Failed to retrieve clients"))
		return
	}

	response.RespondWithOK(c, clients)
}

// GetByID returns a client by ID
func (ctrl *ClientController) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.RespondWithAppError(c, errors.NewBadRequestError("Invalid client ID"))
		return
	}

	client, err := ctrl.service.FindByID(uint(id))
	if err != nil {
		response.RespondWithAppError(c, errors.NewNotFoundError("Client not found"))
		return
	}

	response.RespondWithOK(c, client)
}

// Create creates a new client
func (ctrl *ClientController) Create(c *gin.Context) {
	var client domain.Client
	if err := c.ShouldBindJSON(&client); err != nil {
		response.RespondWithError(c, http.StatusBadRequest, "Invalid request format: "+err.Error())
		return
	}

	if err := ctrl.service.Create(&client); err != nil {
		logrus.WithError(err).Error("Failed to create client")
		response.RespondWithAppError(c, errors.NewBadRequestError(err.Error()))
		return
	}

	response.RespondWithCreated(c, client)
}

// Update updates a client
func (ctrl *ClientController) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.RespondWithAppError(c, errors.NewBadRequestError("Invalid client ID"))
		return
	}

	var client domain.Client
	if err := c.ShouldBindJSON(&client); err != nil {
		response.RespondWithError(c, http.StatusBadRequest, "Invalid request format: "+err.Error())
		return
	}

	client.ClientID = uint(id)

	if err := ctrl.service.Update(&client); err != nil {
		logrus.WithError(err).Error("Failed to update client")
		response.RespondWithAppError(c, errors.NewBadRequestError(err.Error()))
		return
	}

	response.RespondWithOK(c, client)
}

// Delete deletes a client
func (ctrl *ClientController) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.RespondWithAppError(c, errors.NewBadRequestError("Invalid client ID"))
		return
	}

	if err := ctrl.service.Delete(uint(id)); err != nil {
		logrus.WithError(err).Error("Failed to delete client")
		response.RespondWithAppError(c, errors.NewBadRequestError(err.Error()))
		return
	}

	response.RespondWithNoContent(c)
}

// Method aliases to match route naming conventions
func (ctrl *ClientController) ListClients(c *gin.Context) {
	ctrl.GetAll(c)
}

func (ctrl *ClientController) GetClient(c *gin.Context) {
	ctrl.GetByID(c)
}

func (ctrl *ClientController) CreateClient(c *gin.Context) {
	ctrl.Create(c)
}

func (ctrl *ClientController) UpdateClient(c *gin.Context) {
	ctrl.Update(c)
}

func (ctrl *ClientController) DeleteClient(c *gin.Context) {
	ctrl.Delete(c)
}
