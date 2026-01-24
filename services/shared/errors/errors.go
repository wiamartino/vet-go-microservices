package errors

import "net/http"

// ErrorType defines the type of error that occurred
type ErrorType int

const (
	ValidationError ErrorType = iota
	NotFoundError
	ConflictError
	UnauthorizedError
	ForbiddenError
	InternalError
	BadRequestError
	ServiceUnavailableError
)

// AppError represents an application error with proper HTTP status mapping
type AppError struct {
	Type    ErrorType
	Message string
	Code    string
	Details map[string]interface{}
}

// Error implements the error interface
func (e *AppError) Error() string {
	return e.Message
}

// StatusCode returns the appropriate HTTP status code for this error
func (e *AppError) StatusCode() int {
	switch e.Type {
	case ValidationError:
		return http.StatusBadRequest
	case NotFoundError:
		return http.StatusNotFound
	case ConflictError:
		return http.StatusConflict
	case UnauthorizedError:
		return http.StatusUnauthorized
	case ForbiddenError:
		return http.StatusForbidden
	case InternalError:
		return http.StatusInternalServerError
	case BadRequestError:
		return http.StatusBadRequest
	case ServiceUnavailableError:
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}

// Constructor functions for common errors
func NewValidationError(message string) *AppError {
	return &AppError{Type: ValidationError, Message: message, Code: "VALIDATION_ERROR"}
}

func NewNotFoundError(message string) *AppError {
	return &AppError{Type: NotFoundError, Message: message, Code: "NOT_FOUND"}
}

func NewConflictError(message string) *AppError {
	return &AppError{Type: ConflictError, Message: message, Code: "CONFLICT"}
}

func NewUnauthorizedError(message string) *AppError {
	return &AppError{Type: UnauthorizedError, Message: message, Code: "UNAUTHORIZED"}
}

func NewForbiddenError(message string) *AppError {
	return &AppError{Type: ForbiddenError, Message: message, Code: "FORBIDDEN"}
}

func NewInternalError(message string) *AppError {
	return &AppError{Type: InternalError, Message: message, Code: "INTERNAL_ERROR"}
}

func NewBadRequestError(message string) *AppError {
	return &AppError{Type: BadRequestError, Message: message, Code: "BAD_REQUEST"}
}

func NewServiceUnavailableError(message string) *AppError {
	return &AppError{Type: ServiceUnavailableError, Message: message, Code: "SERVICE_UNAVAILABLE"}
}

// IsAppError checks if an error is an AppError
func IsAppError(err error) bool {
	_, ok := err.(*AppError)
	return ok
}
