package controllers

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"github.com/vet-go/appointment-service/application"
	sharedErrors "github.com/vet-go/shared/errors"
	"github.com/vet-go/shared/response"
)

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
