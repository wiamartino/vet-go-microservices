package application

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/sirupsen/logrus"
)

// PetBilling tells whether billing holds payments for a pet.
type PetBilling interface {
	HasPayments(petID uint, authHeader string) (bool, error)
}

// HTTPBilling asks billing-service, through its pet invoices endpoint.
type HTTPBilling struct {
	baseURL string
	client  *http.Client
}

// NewHTTPBilling creates a billing client for the given base URL.
func NewHTTPBilling(baseURL string) *HTTPBilling {
	return &HTTPBilling{baseURL: baseURL, client: &http.Client{Timeout: 10 * time.Second}}
}

// HasPayments reports whether any of the pet's invoices has a payment. An
// unreachable or failing billing-service is a 502: without the answer the
// pet can't safely be deleted.
func (b *HTTPBilling) HasPayments(petID uint, authHeader string) (bool, error) {
	unavailable := badGateway("failed to check the pet's invoices with billing service")

	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/api/v1/pets/%d/invoices", b.baseURL, petID), nil)
	if err != nil {
		return false, err
	}
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	resp, err := b.client.Do(req)
	if err != nil {
		logrus.WithError(err).Error("Failed to reach billing service")
		return false, unavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		logrus.WithField("status", resp.StatusCode).Error("Unexpected billing service response listing pet invoices")
		return false, unavailable
	}

	var body struct {
		Data []struct {
			PaidAmount float64           `json:"paid_amount"`
			Payments   []json.RawMessage `json:"payments"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		logrus.WithError(err).Error("Failed to decode billing service response")
		return false, unavailable
	}
	for _, invoice := range body.Data {
		if invoice.PaidAmount > 0 || len(invoice.Payments) > 0 {
			return true, nil
		}
	}
	return false, nil
}
