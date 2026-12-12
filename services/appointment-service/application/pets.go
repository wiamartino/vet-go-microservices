package application

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/sirupsen/logrus"
)

// PetChecker confirms that a pet exists and belongs to a client. authHeader
// is the caller's Authorization header, forwarded so client-service
// authorizes the lookup as the original caller.
type PetChecker interface {
	CheckPetOwner(petID, clientID uint, authHeader string) error
}

// HTTPPetChecker asks client-service, which owns pets.
type HTTPPetChecker struct {
	clientServiceURL string
	client           *http.Client
}

func NewHTTPPetChecker(clientServiceURL string) *HTTPPetChecker {
	return &HTTPPetChecker{clientServiceURL: clientServiceURL, client: &http.Client{Timeout: 10 * time.Second}}
}

func (p *HTTPPetChecker) CheckPetOwner(petID, clientID uint, authHeader string) error {
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/api/v1/pets/%d", p.clientServiceURL, petID), nil)
	if err != nil {
		return err
	}
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	resp, err := p.client.Do(req)
	if err != nil {
		logrus.WithError(err).Error("Failed to reach client service to validate pet")
		return badGateway("failed to validate pet with client service")
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return badRequest("pet not found")
	default:
		logrus.WithField("status", resp.StatusCode).Error("Unexpected client service response validating pet")
		return badGateway("failed to validate pet with client service")
	}

	var pet struct {
		Data struct {
			ClientID uint `json:"client_id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&pet); err != nil {
		logrus.WithError(err).Error("Failed to parse client service pet response")
		return badGateway("failed to validate pet with client service")
	}
	if pet.Data.ClientID != clientID {
		return badRequest("pet does not belong to the specified client")
	}
	return nil
}
