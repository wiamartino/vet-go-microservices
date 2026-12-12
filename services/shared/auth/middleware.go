// Package auth authenticates requests inside each service by validating
// the bearer token locally, with the JWT secret the auth service signs
// tokens with. No call to the auth service is needed per request, so
// protected routes keep working while the auth service is down.
package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/vet-go/shared/jwt"
)

// Context keys set on every authenticated request.
const (
	ContextUserID    = "user_id"    // uint
	ContextUserEmail = "user_email" // string
	ContextUserRole  = "user_role"  // string
)

// ErrorResponder writes an error response in the calling service's format.
type ErrorResponder func(c *gin.Context, status int, message string)

// Middleware returns a Gin handler that accepts only requests carrying a
// valid "Authorization: Bearer <token>" header signed with secret, and
// stores the token's user in the request context. Failures are answered
// with 401 through respond and abort the request.
func Middleware(secret string, respond ErrorResponder) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := bearerToken(c.GetHeader("Authorization"))
		if !ok {
			msg := "Invalid authorization header format"
			if c.GetHeader("Authorization") == "" {
				msg = "Authorization header is required"
			}
			respond(c, http.StatusUnauthorized, msg)
			c.Abort()
			return
		}

		claims, err := jwt.ParseToken(token, secret)
		if err != nil {
			respond(c, http.StatusUnauthorized, "Invalid or expired token")
			c.Abort()
			return
		}

		c.Set(ContextUserID, claims.UserID)
		c.Set(ContextUserEmail, claims.Email)
		c.Set(ContextUserRole, claims.Role)
		c.Next()
	}
}

// bearerToken extracts the token from an Authorization header value. The
// scheme name is case-insensitive (RFC 7235).
func bearerToken(header string) (string, bool) {
	scheme, token, found := strings.Cut(header, " ")
	token = strings.TrimSpace(token)
	if !found || !strings.EqualFold(scheme, "Bearer") || token == "" {
		return "", false
	}
	return token, true
}
