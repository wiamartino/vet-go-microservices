package routes

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"api-gateway/config"
)

// fakeBackend records which service received a request.
func fakeBackend(t *testing.T, name string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "text/plain")
		w.Header().Set("X-Backend", name)
		_, _ = w.Write([]byte(name + " " + r.Method + " " + r.URL.Path + " " + string(body)))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func setupGateway(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	cfg := &config.Config{
		AuthServiceURL:        fakeBackend(t, "auth").URL,
		ClientServiceURL:      fakeBackend(t, "client").URL,
		AppointmentServiceURL: fakeBackend(t, "appointment").URL,
		MedicalServiceURL:     fakeBackend(t, "medical").URL,
		BillingServiceURL:     fakeBackend(t, "billing").URL,
	}
	return SetupRoutes(cfg)
}

func TestGatewayRoutesToOwningService(t *testing.T) {
	router := setupGateway(t)

	cases := []struct {
		method, path, wantBackend string
	}{
		{"POST", "/api/v1/auth/login", "auth"},
		{"GET", "/api/v1/users", "auth"},
		{"POST", "/api/v1/users", "auth"},
		{"PATCH", "/api/v1/users/5/role", "auth"},
		{"DELETE", "/api/v1/users/5", "auth"},
		{"GET", "/api/v1/clients", "client"},
		{"POST", "/api/v1/clients", "client"},
		{"GET", "/api/v1/clients/7", "client"},
		{"GET", "/api/v1/clients/7/pets", "client"},
		{"GET", "/api/v1/clients/7/appointments", "appointment"},
		{"GET", "/api/v1/clients/7/invoices", "billing"},
		{"GET", "/api/v1/pets", "client"},
		{"GET", "/api/v1/pets/3", "client"},
		{"GET", "/api/v1/pets/3/allergies/active", "client"},
		{"GET", "/api/v1/pets/3/medical-records", "medical"},
		{"GET", "/api/v1/pets/3/appointments", "appointment"},
		{"GET", "/api/v1/pets/3/invoices", "billing"},
		{"POST", "/api/v1/allergies", "client"},
		{"GET", "/api/v1/appointments/range", "appointment"},
		{"GET", "/api/v1/veterinarians/2/appointments", "appointment"},
		{"GET", "/api/v1/medical-records/1", "medical"},
		{"GET", "/api/v1/pets/3/vaccinations", "medical"},
		{"GET", "/api/v1/pets/3/surgeries", "medical"},
		{"GET", "/api/v1/treatments", "medical"},
		{"POST", "/api/v1/treatments", "medical"},
		{"PUT", "/api/v1/medications/4", "medical"},
		{"GET", "/api/v1/vaccinations/due", "medical"},
		{"PATCH", "/api/v1/vaccinations/4/complete", "medical"},
		{"GET", "/api/v1/surgeries/scheduled", "medical"},
		{"PATCH", "/api/v1/surgeries/4/start", "medical"},
		{"GET", "/api/v1/allergies/severity", "client"},
		{"PATCH", "/api/v1/allergies/4/deactivate", "client"},
		{"GET", "/api/v1/invoices", "billing"},
		{"POST", "/api/v1/payments", "billing"},
	}

	for _, tc := range cases {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{"x":1}`))
			router.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Fatalf("status = %d, body = %q", w.Code, w.Body.String())
			}
			if got := w.Header().Get("X-Backend"); got != tc.wantBackend {
				t.Fatalf("routed to %q, want %q", got, tc.wantBackend)
			}
			// Path must be forwarded unchanged.
			want := tc.wantBackend + " " + tc.method + " " + tc.path + " "
			if !strings.HasPrefix(w.Body.String(), want) {
				t.Fatalf("body = %q, want prefix %q", w.Body.String(), want)
			}
		})
	}
}

func TestGatewaySendsOnlyItsOwnCORSHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	// A backend that sets its own CORS headers, as every service does.
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Expose-Headers", "Content-Length")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success"}`))
	}))
	t.Cleanup(backend.Close)
	u := backend.URL

	for _, origins := range []string{"", "http://localhost:4200"} {
		t.Run("CORS_ORIGINS="+origins, func(t *testing.T) {
			t.Setenv("CORS_ORIGINS", origins)
			router := SetupRoutes(&config.Config{
				AuthServiceURL: u, ClientServiceURL: u, AppointmentServiceURL: u,
				MedicalServiceURL: u, BillingServiceURL: u,
			})

			w := httptest.NewRecorder()
			req := httptest.NewRequest("GET", "/api/v1/clients", nil)
			req.Header.Set("Origin", "http://localhost:4200")
			router.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Fatalf("status = %d, body = %q", w.Code, w.Body.String())
			}
			got := w.Header().Values("Access-Control-Allow-Origin")
			want := "*"
			if origins != "" {
				want = origins
			}
			if len(got) != 1 || got[0] != want {
				t.Fatalf("Access-Control-Allow-Origin = %q, want exactly [%q]", got, want)
			}
			if n := len(w.Header().Values("Access-Control-Expose-Headers")); n != 1 {
				t.Fatalf("Access-Control-Expose-Headers sent %d times, want 1", n)
			}
		})
	}
}

func TestGatewayBackendDownSendsSingleResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dead := httptest.NewServer(http.NotFoundHandler())
	deadURL := dead.URL
	dead.Close() // nothing listening any more

	router := SetupRoutes(&config.Config{
		AuthServiceURL: deadURL, ClientServiceURL: deadURL, AppointmentServiceURL: deadURL,
		MedicalServiceURL: deadURL, BillingServiceURL: deadURL,
	})

	// First requests fail at the transport level -> 502, once trip -> 503.
	for i := 0; i < 5; i++ {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/clients", nil))

		if w.Code != http.StatusBadGateway && w.Code != http.StatusServiceUnavailable {
			t.Fatalf("request %d: status = %d", i, w.Code)
		}
		// Exactly one JSON document must be written.
		if n := strings.Count(w.Body.String(), `"status":"error"`); n != 1 {
			t.Fatalf("request %d: expected one response body, got %q", i, w.Body.String())
		}
		if i >= 3 && w.Code != http.StatusServiceUnavailable {
			t.Fatalf("request %d: expected open circuit (503), got %d", i, w.Code)
		}
	}
}
