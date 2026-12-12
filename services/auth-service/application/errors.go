package application

import (
	"errors"
	"net/http"

	"github.com/vet-go/auth-service/domain"
)

// ServiceError is a business-rule error carrying the HTTP status that
// best describes it. Any other error is an unexpected internal failure.
type ServiceError struct {
	Status  int
	Message string
}

func (e *ServiceError) Error() string { return e.Message }

func badRequest(msg string) error { return &ServiceError{Status: http.StatusBadRequest, Message: msg} }
func unauthorized(msg string) error {
	return &ServiceError{Status: http.StatusUnauthorized, Message: msg}
}
func notFound(msg string) error { return &ServiceError{Status: http.StatusNotFound, Message: msg} }
func conflict(msg string) error { return &ServiceError{Status: http.StatusConflict, Message: msg} }

// mapRepoErr turns repository sentinel errors into ServiceErrors.
func mapRepoErr(err error) error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return notFound("user not found")
	case errors.Is(err, domain.ErrLastAdmin):
		return conflict(domain.ErrLastAdmin.Error())
	}
	return err
}
