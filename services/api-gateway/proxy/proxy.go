package proxy

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/sony/gobreaker"

	"github.com/vet-go/shared/response"
)

// ServiceProxy handles proxying requests to backend services
type ServiceProxy struct {
	serviceURL     string
	circuitBreaker *gobreaker.CircuitBreaker
	client         *http.Client
}

// statusClientClosedRequest is the non-standard status (from nginx) recorded
// for a request the client abandoned before the backend answered.
const statusClientClosedRequest = 499

// proxiedResponse is a fully-read backend response.
type proxiedResponse struct {
	status int
	header http.Header
	body   []byte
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
		// A request the client cancelled says nothing about the backend's
		// health, so it must not count towards tripping the breaker.
		IsSuccessful: func(err error) bool {
			return err == nil || errors.Is(err, context.Canceled)
		},
		OnStateChange: func(name string, from gobreaker.State, to gobreaker.State) {
			logrus.Warnf("Circuit breaker '%s' state changed from %s to %s", name, from, to)
		},
	}

	return &ServiceProxy{
		serviceURL:     serviceURL,
		circuitBreaker: gobreaker.NewCircuitBreaker(settings),
		client: &http.Client{
			Timeout: time.Second * 30,
			// Pass redirects through to the caller instead of following them
			// here, as a transparent reverse proxy should.
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

// ProxyRequest forwards the request to the backend service. It is the only
// place that writes the response, so exactly one response is always sent.
func (sp *ServiceProxy) ProxyRequest(c *gin.Context) {
	result, err := sp.circuitBreaker.Execute(func() (interface{}, error) {
		return sp.forwardRequest(c)
	})

	if err != nil {
		if errors.Is(err, context.Canceled) {
			// The client went away; nobody is waiting for a response.
			logrus.WithField("path", c.Request.URL.Path).Debug("Proxy request cancelled by client")
			c.AbortWithStatus(statusClientClosedRequest)
			return
		}
		if errors.Is(err, gobreaker.ErrOpenState) || errors.Is(err, gobreaker.ErrTooManyRequests) {
			logrus.WithError(err).Warn("Circuit breaker rejected request")
			response.RespondWithError(c, http.StatusServiceUnavailable, "Service temporarily unavailable")
			return
		}
		logrus.WithError(err).Error("Proxy request failed")
		response.RespondWithError(c, http.StatusBadGateway, "Failed to reach backend service")
		return
	}

	resp := result.(*proxiedResponse)
	for key, values := range resp.header {
		if isHopByHopHeader(key) || isCORSHeader(key) || strings.EqualFold(key, "Content-Length") {
			continue
		}
		for _, value := range values {
			c.Writer.Header().Add(key, value)
		}
	}
	c.Data(resp.status, resp.header.Get("Content-Type"), resp.body)
}

// forwardRequest sends the request to the backend and reads the full
// response. It never writes to c; errors are reported to the caller.
func (sp *ServiceProxy) forwardRequest(c *gin.Context) (*proxiedResponse, error) {
	// Build target URL
	targetURL := sp.serviceURL + c.Request.URL.Path
	if c.Request.URL.RawQuery != "" {
		targetURL += "?" + c.Request.URL.RawQuery
	}

	// Read request body
	var bodyBytes []byte
	if c.Request.Body != nil {
		var err error
		bodyBytes, err = io.ReadAll(c.Request.Body)
		if err != nil {
			return nil, fmt.Errorf("read request body: %w", err)
		}
		c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	}

	req, err := http.NewRequestWithContext(c.Request.Context(), c.Request.Method, targetURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("create proxy request: %w", err)
	}

	// Copy headers
	for key, values := range c.Request.Header {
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

	resp, err := sp.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send proxy request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read backend response: %w", err)
	}

	return &proxiedResponse{status: resp.StatusCode, header: resp.Header, body: body}, nil
}

// isCORSHeader reports whether a response header is a CORS header. The
// gateway's own CORS middleware is the only source of these: the services
// set their own too, and passing both on would send the browser two
// Access-Control-Allow-Origin values, which it rejects.
func isCORSHeader(header string) bool {
	return strings.HasPrefix(strings.ToLower(header), "access-control-")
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
