package application

import (
	"errors"
	"net/http"

	"github.com/vet-go/client-service/domain"
)

// ServiceError is a business-rule error carrying the HTTP status that
// best describes it. Any other error is an unexpected internal failure.
type ServiceError struct {
	Status  int
	Message string
}

func (e *ServiceError) Error() string { return e.Message }

func badRequest(msg string) error { return &ServiceError{Status: http.StatusBadRequest, Message: msg} }
func notFound(msg string) error   { return &ServiceError{Status: http.StatusNotFound, Message: msg} }
func conflict(msg string) error   { return &ServiceError{Status: http.StatusConflict, Message: msg} }
func badGateway(msg string) error { return &ServiceError{Status: http.StatusBadGateway, Message: msg} }

// mapNotFound turns a repository "not found" into a 404 ServiceError.
func mapNotFound(err error, what string) error {
	if errors.Is(err, domain.ErrNotFound) {
		return notFound(what + " not found")
	}
	return err
}

// mapMissingRef turns a repository "not found" for a record the request
// refers to (rather than the one it addresses) into a 400 ServiceError.
func mapMissingRef(err error, what string) error {
	if errors.Is(err, domain.ErrNotFound) {
		return badRequest(what + " not found")
	}
	return err
}
