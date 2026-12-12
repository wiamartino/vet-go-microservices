package application

import (
	"fmt"
	"net/http"
	"time"

	"github.com/sirupsen/logrus"
)

// References checks that records owned by other services exist. authHeader
// is the caller's Authorization header, forwarded so the owning service
// authorizes the lookup as the original caller.
type References interface {
	CheckPet(petID uint, authHeader string) error
	CheckVeterinarian(veterinarianID uint, authHeader string) error
}

// HTTPReferences looks records up through the owning services' REST APIs:
// pets in client-service and veterinarians in appointment-service.
type HTTPReferences struct {
	clientServiceURL      string
	appointmentServiceURL string
	client                *http.Client
}

func NewHTTPReferences(clientServiceURL, appointmentServiceURL string) *HTTPReferences {
	return &HTTPReferences{
		clientServiceURL:      clientServiceURL,
		appointmentServiceURL: appointmentServiceURL,
		client:                &http.Client{Timeout: 10 * time.Second},
	}
}

func (r *HTTPReferences) CheckPet(petID uint, authHeader string) error {
	return r.check(fmt.Sprintf("%s/api/v1/pets/%d", r.clientServiceURL, petID), "pet", "client service", authHeader)
}

func (r *HTTPReferences) CheckVeterinarian(veterinarianID uint, authHeader string) error {
	return r.check(fmt.Sprintf("%s/api/v1/veterinarians/%d", r.appointmentServiceURL, veterinarianID), "veterinarian", "appointment service", authHeader)
}

// check maps the owning service's answer: 200 means the record exists, 404
// means the request named a record that doesn't (400 to our caller), and
// anything else means we couldn't find out (502).
func (r *HTTPReferences) check(url, what, service, authHeader string) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	resp, err := r.client.Do(req)
	if err != nil {
		logrus.WithError(err).Errorf("Failed to reach %s to validate %s", service, what)
		return badGateway(fmt.Sprintf("failed to validate %s with %s", what, service))
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusNotFound:
		return badRequest(what + " not found")
	default:
		logrus.WithField("status", resp.StatusCode).Errorf("Unexpected %s response validating %s", service, what)
		return badGateway(fmt.Sprintf("failed to validate %s with %s", what, service))
	}
}
