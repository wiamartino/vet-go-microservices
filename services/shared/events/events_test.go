package events

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/vet-go/shared/jwt"
)

func serve(t *testing.T, handlers map[string]HandlerFunc, body string) int {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST(Path, Handler(handlers))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, Path, strings.NewReader(body)))
	return w.Code
}

func TestHandlerRunsHandlerForEventType(t *testing.T) {
	var got Event
	handlers := map[string]HandlerFunc{PetDeleted: func(e Event) error { got = e; return nil }}

	code := serve(t, handlers, `{"id":"e1","type":"pet.deleted","pet_id":7}`)
	if code != http.StatusNoContent || got.ID != "e1" || got.PetID != 7 {
		t.Fatalf("code %d, event %+v", code, got)
	}
}

func TestHandlerAnswersSoPublisherRetriesOnlyOnFailure(t *testing.T) {
	failing := map[string]HandlerFunc{PetDeleted: func(Event) error { return errors.New("db down") }}
	cases := []struct {
		name     string
		handlers map[string]HandlerFunc
		body     string
		want     int
	}{
		{"handler error: retry", failing, `{"id":"e1","type":"pet.deleted","pet_id":7}`, http.StatusInternalServerError},
		{"unhandled type: acknowledged", failing, `{"id":"e2","type":"client.renamed"}`, http.StatusNoContent},
		{"malformed JSON", failing, `{`, http.StatusBadRequest},
		{"missing id", failing, `{"type":"pet.deleted","pet_id":7}`, http.StatusBadRequest},
		{"pet.deleted without pet", failing, `{"id":"e3","type":"pet.deleted"}`, http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if code := serve(t, tc.handlers, tc.body); code != tc.want {
				t.Fatalf("code %d, want %d", code, tc.want)
			}
		})
	}
}

func TestServiceTokenCarriesServiceRole(t *testing.T) {
	t.Setenv("JWT_SECRET_KEY", "events-test-secret")
	tok, err := ServiceToken("client-service")
	if err != nil {
		t.Fatal(err)
	}
	claims, err := jwt.ValidateToken(tok)
	if err != nil {
		t.Fatal(err)
	}
	if claims.Role != RoleService || claims.Email != "client-service" || claims.UserID != 0 {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestNewEventsHaveUniqueIDs(t *testing.T) {
	a, b := New(PetDeleted), New(PetDeleted)
	if a.ID == "" || a.ID == b.ID || a.Type != PetDeleted || a.OccurredAt.IsZero() {
		t.Fatalf("bad events: %+v %+v", a, b)
	}
}
