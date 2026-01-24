package httpclient

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/sony/gobreaker"
)

// Client wraps http.Client with circuit breaker
type Client struct {
	httpClient *http.Client
	cb         *gobreaker.CircuitBreaker
}

// NewClient creates a new HTTP client with circuit breaker
func NewClient(serviceName string) *Client {
	settings := gobreaker.Settings{
		Name:        serviceName,
		MaxRequests: 3,
		Interval:    time.Second * 10,
		Timeout:     time.Second * 30,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
			return counts.Requests >= 3 && failureRatio >= 0.6
		},
		OnStateChange: func(name string, from gobreaker.State, to gobreaker.State) {
			logrus.WithFields(logrus.Fields{
				"service": name,
				"from":    from.String(),
				"to":      to.String(),
			}).Info("Circuit breaker state changed")
		},
	}

	return &Client{
		httpClient: &http.Client{
			Timeout: time.Second * 30,
		},
		cb: gobreaker.NewCircuitBreaker(settings),
	}
}

// Get performs a GET request with circuit breaker
func (c *Client) Get(url string, headers map[string]string) (*http.Response, error) {
	return c.do("GET", url, nil, headers)
}

// Post performs a POST request with circuit breaker
func (c *Client) Post(url string, body interface{}, headers map[string]string) (*http.Response, error) {
	return c.do("POST", url, body, headers)
}

// Put performs a PUT request with circuit breaker
func (c *Client) Put(url string, body interface{}, headers map[string]string) (*http.Response, error) {
	return c.do("PUT", url, body, headers)
}

// Delete performs a DELETE request with circuit breaker
func (c *Client) Delete(url string, headers map[string]string) (*http.Response, error) {
	return c.do("DELETE", url, nil, headers)
}

// do performs the actual HTTP request through circuit breaker
func (c *Client) do(method, url string, body interface{}, headers map[string]string) (*http.Response, error) {
	result, err := c.cb.Execute(func() (interface{}, error) {
		var bodyReader io.Reader
		if body != nil {
			jsonBody, err := json.Marshal(body)
			if err != nil {
				return nil, fmt.Errorf("failed to marshal request body: %w", err)
			}
			bodyReader = bytes.NewBuffer(jsonBody)
		}

		req, err := http.NewRequest(method, url, bodyReader)
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %w", err)
		}

		// Set default headers
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")

		// Set custom headers
		for key, value := range headers {
			req.Header.Set(key, value)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("request failed: %w", err)
		}

		// Consider 5xx errors as failures for circuit breaker
		if resp.StatusCode >= 500 {
			return resp, fmt.Errorf("server error: %d", resp.StatusCode)
		}

		return resp, nil
	})

	if err != nil {
		return nil, err
	}

	return result.(*http.Response), nil
}

// DecodeResponse decodes JSON response into target
func DecodeResponse(resp *http.Response, target interface{}) error {
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	return json.NewDecoder(resp.Body).Decode(target)
}

// NewHTTPClient creates a default HTTP client without circuit breaker
// This is a simpler client for basic HTTP operations
func NewHTTPClient() *http.Client {
	return &http.Client{
		Timeout: time.Second * 30,
	}
}
