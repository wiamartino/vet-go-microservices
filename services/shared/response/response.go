package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vet-go/shared/errors"
)

// ErrorResponse represents a standardized error response
type ErrorResponse struct {
	Status  string                 `json:"status"`
	Code    string                 `json:"code"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// SuccessResponse represents a standardized success response
type SuccessResponse struct {
	Status string      `json:"status"`
	Data   interface{} `json:"data,omitempty"`
}

// RespondWithError sends a standardized error response
func RespondWithError(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, ErrorResponse{
		Status:  "error",
		Code:    "ERROR",
		Message: message,
	})
}

// RespondWithAppError sends an AppError response
func RespondWithAppError(c *gin.Context, err *errors.AppError) {
	c.JSON(err.StatusCode(), ErrorResponse{
		Status:  "error",
		Code:    err.Code,
		Message: err.Message,
		Details: err.Details,
	})
}

// RespondWithValidationError sends validation errors
func RespondWithValidationError(c *gin.Context, validationErrors map[string]string) {
	details := make(map[string]interface{})
	details["validation_errors"] = validationErrors

	c.JSON(http.StatusBadRequest, ErrorResponse{
		Status:  "error",
		Code:    "VALIDATION_ERROR",
		Message: "Validation failed",
		Details: details,
	})
}

// RespondWithSuccess sends a success response
func RespondWithSuccess(c *gin.Context, statusCode int, data interface{}) {
	c.JSON(statusCode, SuccessResponse{
		Status: "success",
		Data:   data,
	})
}

// RespondWithCreated sends a 201 Created response
func RespondWithCreated(c *gin.Context, data interface{}) {
	RespondWithSuccess(c, http.StatusCreated, data)
}

// RespondWithOK sends a 200 OK response
func RespondWithOK(c *gin.Context, data interface{}) {
	RespondWithSuccess(c, http.StatusOK, data)
}

// RespondWithNoContent sends a 204 No Content response
func RespondWithNoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// RouteNotFound answers requests that match no route, for router.NoRoute,
// so unknown paths get the same error envelope as everything else.
func RouteNotFound(c *gin.Context) {
	RespondWithError(c, http.StatusNotFound, "Route not found: "+c.Request.URL.Path)
}
