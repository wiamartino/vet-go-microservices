package middlewares

import (
	"os"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"github.com/vet-go/shared/auth"
	"github.com/vet-go/shared/response"
)

// AuthMiddleware authenticates requests by validating the bearer token
// locally with JWT_SECRET_KEY, the secret the auth service signs tokens
// with, so no call to the auth service is made per request. It stops the
// service at start-up if the secret is not set.
func AuthMiddleware() gin.HandlerFunc {
	secret := os.Getenv("JWT_SECRET_KEY")
	if secret == "" {
		logrus.Fatal("JWT_SECRET_KEY must be set: tokens are validated locally with it")
	}
	return auth.Middleware(secret, func(c *gin.Context, status int, message string) {
		response.RespondWithError(c, status, message)
	})
}

// RequireRole lets a request through only if the authenticated user has
// one of roles (401 without a user, 403 otherwise).
func RequireRole(roles ...string) gin.HandlerFunc {
	return auth.RequireRole(roles...)
}
