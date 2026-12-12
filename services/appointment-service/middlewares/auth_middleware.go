package middlewares

import (
	"os"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"github.com/vet-go/shared/auth"
	sharedErrors "github.com/vet-go/shared/errors"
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

// RequireRole checks if the authenticated user has one of the required roles
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("user_role")
		if !exists {
			response.RespondWithAppError(c, sharedErrors.NewUnauthorizedError("User role not found"))
			c.Abort()
			return
		}

		roleStr, ok := userRole.(string)
		if !ok {
			response.RespondWithAppError(c, sharedErrors.NewInternalError("Invalid user role"))
			c.Abort()
			return
		}

		// Check if user has one of the required roles
		for _, role := range roles {
			if roleStr == role {
				c.Next()
				return
			}
		}

		response.RespondWithAppError(c, sharedErrors.NewForbiddenError("Insufficient permissions"))
		c.Abort()
	}
}
