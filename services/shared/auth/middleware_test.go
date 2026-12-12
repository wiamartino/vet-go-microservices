package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	jwtlib "github.com/golang-jwt/jwt/v5"

	"github.com/vet-go/shared/jwt"
)

const secret = "middleware-test-secret"

func signed(t *testing.T, key string, exp time.Time) string {
	t.Helper()
	claims := &jwt.Claims{UserID: 42, Email: "vet@example.com", Role: "veterinarian",
		RegisteredClaims: jwtlib.RegisteredClaims{ExpiresAt: jwtlib.NewNumericDate(exp)}}
	tok, err := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims).SignedString([]byte(key))
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

// newRouter protects GET /me with the middleware; the handler echoes the
// user the middleware stored in the context.
func newRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	respond := func(c *gin.Context, status int, msg string) {
		c.JSON(status, gin.H{"message": msg})
	}
	r.GET("/me", Middleware(secret, respond), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"user_id": c.MustGet(ContextUserID).(uint),
			"email":   c.MustGet(ContextUserEmail).(string),
			"role":    c.MustGet(ContextUserRole).(string),
		})
	})
	return r
}

func do(r *gin.Engine, authHeader string) (*httptest.ResponseRecorder, map[string]any) {
	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	var body map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	return w, body
}

func TestValidTokenSetsUserWithoutCallingAuthService(t *testing.T) {
	r := newRouter()
	tok := signed(t, secret, time.Now().Add(time.Hour))

	for _, header := range []string{"Bearer " + tok, "bearer " + tok} {
		w, body := do(r, header)
		if w.Code != http.StatusOK {
			t.Fatalf("%q: status %d, body %v", header[:7], w.Code, body)
		}
		if body["user_id"] != float64(42) || body["email"] != "vet@example.com" || body["role"] != "veterinarian" {
			t.Fatalf("unexpected user in context: %v", body)
		}
	}
}

func TestRejectedRequests(t *testing.T) {
	r := newRouter()
	cases := []struct {
		name, header, message string
	}{
		{"no header", "", "Authorization header is required"},
		{"basic scheme", "Basic dXNlcjpwYXNz", "Invalid authorization header format"},
		{"bearer without token", "Bearer ", "Invalid authorization header format"},
		{"garbage token", "Bearer not-a-jwt", "Invalid or expired token"},
		{"expired token", "Bearer " + signed(t, secret, time.Now().Add(-time.Minute)), "Invalid or expired token"},
		{"signed with another secret", "Bearer " + signed(t, "another-secret", time.Now().Add(time.Hour)), "Invalid or expired token"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w, body := do(r, tc.header)
			if w.Code != http.StatusUnauthorized || body["message"] != tc.message {
				t.Fatalf("got %d %v, want 401 %q", w.Code, body, tc.message)
			}
		})
	}
}

func TestParseTokenRejectsEmptySecret(t *testing.T) {
	// A token signed with an empty key must not validate against an unset secret.
	tok := signed(t, "", time.Now().Add(time.Hour))
	if _, err := jwt.ParseToken(tok, ""); err == nil {
		t.Fatal("expected an error for an empty secret")
	}
}
