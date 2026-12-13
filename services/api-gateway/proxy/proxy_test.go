package proxy

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sony/gobreaker"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// serve runs the proxy for one request with the given context and returns
// the recorded response.
func serve(sp *ServiceProxy, ctx context.Context, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, path, nil).WithContext(ctx)
	sp.ProxyRequest(c)
	return w
}

func TestClientCancellationDoesNotTripBreaker(t *testing.T) {
	received := make(chan struct{}, 16)
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" {
			received <- struct{}{}
			// Never answer: wait until the gateway gives up on us.
			<-r.Context().Done()
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer backend.Close()

	sp := NewServiceProxy("medical-service", backend.URL)

	// Several requests in flight, all abandoned by the client before the
	// backend answers, like a browser leaving the dashboard.
	const cancelled = 5
	done := make(chan *httptest.ResponseRecorder, cancelled)
	for i := 0; i < cancelled; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		go func() { done <- serve(sp, ctx, "/slow") }()
		select {
		case <-received:
		case <-time.After(5 * time.Second):
			t.Fatalf("backend never received request %d (breaker state %s)", i+1, sp.circuitBreaker.State())
		}
		cancel()
	}
	for i := 0; i < cancelled; i++ {
		select {
		case w := <-done:
			if w.Code != statusClientClosedRequest {
				t.Errorf("cancelled request: got status %d, want %d", w.Code, statusClientClosedRequest)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("cancelled request did not return")
		}
	}

	if state := sp.circuitBreaker.State(); state != gobreaker.StateClosed {
		t.Fatalf("breaker state after client cancellations = %s, want closed", state)
	}
	if failures := sp.circuitBreaker.Counts().TotalFailures; failures != 0 {
		t.Errorf("breaker counted %d failures for client cancellations, want 0", failures)
	}

	w := serve(sp, context.Background(), "/api/v1/vaccinations/due?days=30")
	if w.Code != http.StatusOK {
		t.Fatalf("normal request after cancellations: got status %d, want 200 (body %q)", w.Code, w.Body.String())
	}
	if w.Body.String() != `{"ok":true}` {
		t.Errorf("normal request body = %q", w.Body.String())
	}
}

func TestBackendDownStillTripsBreaker(t *testing.T) {
	// Start and immediately close a server so its address refuses connections.
	backend := httptest.NewServer(http.NotFoundHandler())
	url := backend.URL
	backend.Close()

	sp := NewServiceProxy("medical-service", url)

	for i := 0; i < 3; i++ {
		w := serve(sp, context.Background(), "/api/v1/vaccinations")
		if w.Code != http.StatusBadGateway {
			t.Fatalf("request %d to a down backend: got status %d, want 502", i+1, w.Code)
		}
	}

	if state := sp.circuitBreaker.State(); state != gobreaker.StateOpen {
		t.Fatalf("breaker state after backend failures = %s, want open", state)
	}

	w := serve(sp, context.Background(), "/api/v1/vaccinations")
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("request with open breaker: got status %d, want 503", w.Code)
	}
}
