package proxy

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/sony/gobreaker"
)

// ServiceProxy handles proxying requests to backend services
type ServiceProxy struct {
	serviceURL     string
	circuitBreaker *gobreaker.CircuitBreaker
}

// NewServiceProxy creates a new service proxy with circuit breaker
func NewServiceProxy(serviceName, serviceURL string) *ServiceProxy {
	settings := gobreaker.Settings{
		Name:        serviceName,
		MaxRequests: 3,
		Interval:    time.Second * 60,
		Timeout:     time.Second * 30,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
			return counts.Requests >= 3 && failureRatio >= 0.6
		},
		OnStateChange: func(name string, from gobreaker.State, to gobreaker.State) {
			logrus.Warnf("Circuit breaker '%s' state changed from %s to %s", name, from, to)
		},
	}

	return &ServiceProxy{
		serviceURL:     serviceURL,
		circuitBreaker: gobreaker.NewCircuitBreaker(settings),
	}
}

// ProxyRequest forwards the request to the backend service
func (sp *ServiceProxy) ProxyRequest(c *gin.Context) {
	// Execute request through circuit breaker
	_, err := sp.circuitBreaker.Execute(func() (interface{}, error) {
		return nil, sp.forwardRequest(c)
	})

	if err != nil {
		logrus.WithError(err).Error("Circuit breaker error")
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"success": false,
			"message": "Service temporarily unavailable",
			"error":   err.Error(),
		})
	}
}

func (sp *ServiceProxy) forwardRequest(c *gin.Context) error {
	// Build target URL
	targetURL := sp.serviceURL + c.Request.URL.Path
	if c.Request.URL.RawQuery != "" {
		targetURL += "?" + c.Request.URL.RawQuery
	}

	// Read request body
	var bodyBytes []byte
	if c.Request.Body != nil {
		bodyBytes, _ = io.ReadAll(c.Request.Body)
		c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	}

	// Create new request
	req, err := http.NewRequest(c.Request.Method, targetURL, bytes.NewReader(bodyBytes))
	if err != nil {
		logrus.WithError(err).Error("Failed to create proxy request")
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to create request",
		})
		return err
	}

	// Copy headers
	for key, values := range c.Request.Header {
		// Skip hop-by-hop headers
		if isHopByHopHeader(key) {
			continue
		}
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}

	// Set forwarded headers
	req.Header.Set("X-Forwarded-For", c.ClientIP())
	req.Header.Set("X-Forwarded-Proto", c.Request.Proto)
	req.Header.Set("X-Forwarded-Host", c.Request.Host)

	// Send request
	client := &http.Client{
		Timeout: time.Second * 30,
	}

	resp, err := client.Do(req)
	if err != nil {
		logrus.WithError(err).Error("Failed to send proxy request")
		c.JSON(http.StatusBadGateway, gin.H{
			"success": false,
			"message": "Failed to connect to backend service",
		})
		return err
	}
	defer resp.Body.Close()

	// Copy response headers
	for key, values := range resp.Header {
		if isHopByHopHeader(key) {
			continue
		}
		for _, value := range values {
			c.Header(key, value)
		}
	}

	// Copy response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		logrus.WithError(err).Error("Failed to read response body")
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to read response",
		})
		return err
	}

	// Send response
	c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), body)
	return nil
}

// isHopByHopHeader checks if a header is hop-by-hop
func isHopByHopHeader(header string) bool {
	hopByHopHeaders := []string{
		"Connection",
		"Keep-Alive",
		"Proxy-Authenticate",
		"Proxy-Authorization",
		"Te",
		"Trailers",
		"Transfer-Encoding",
		"Upgrade",
	}

	header = strings.ToLower(header)
	for _, h := range hopByHopHeaders {
		if strings.ToLower(h) == header {
			return true
		}
	}
	return false
}
