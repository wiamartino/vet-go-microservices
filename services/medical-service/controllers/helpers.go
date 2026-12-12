package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"github.com/vet-go/medical-service/application"
	sharedErrors "github.com/vet-go/shared/errors"
	"github.com/vet-go/shared/response"
)

// parseID reads a positive integer path parameter, answering 400 itself
// when it is missing or malformed.
func parseID(c *gin.Context, param, what string) (uint, bool) {
	id, err := strconv.ParseUint(c.Param(param), 10, 32)
	if err != nil || id == 0 {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError("Invalid "+what+" ID"))
		return 0, false
	}
	return uint(id), true
}

// bindJSON decodes the request body, answering 400 itself on failure.
func bindJSON(c *gin.Context, dst interface{}) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		response.RespondWithAppError(c, sharedErrors.NewBadRequestError(err.Error()))
		return false
	}
	return true
}

// respondError answers with the status a business-rule error carries, or
// with a generic 500 (logging the cause) for anything unexpected.
func respondError(c *gin.Context, err error, internalMsg string) {
	var svcErr *application.ServiceError
	if errors.As(err, &svcErr) {
		response.RespondWithError(c, svcErr.Status, svcErr.Message)
		return
	}
	logrus.WithError(err).Error(internalMsg)
	response.RespondWithAppError(c, sharedErrors.NewInternalError(internalMsg))
}

func respondOK(c *gin.Context, data interface{}) {
	response.RespondWithSuccess(c, http.StatusOK, data)
}
