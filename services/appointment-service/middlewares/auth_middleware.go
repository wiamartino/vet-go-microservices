package middlewares

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	sharedErrors "github.com/vet-go/shared/errors"
	"github.com/vet-go/shared/httpclient"
	"github.com/vet-go/shared/response"
)

// UserClaims represents the user information extracted from the validated token
type UserClaims struct {
	UserID uint   `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
}

// ValidateTokenResponse mirrors the auth service's /auth/validate response,
// which is wrapped in the shared success envelope:
// {"status":"success","data":{"valid":true,"user_id":1,"email":"...","role":"..."}}
type ValidateTokenResponse struct {
	Status string `json:"status"`
	Data   struct {
		Valid bool `json:"valid"`
		UserClaims
	} `json:"data"`
}

// AuthMiddleware validates JWT tokens by calling the Auth Service
func AuthMiddleware() gin.HandlerFunc {
	authServiceURL := os.Getenv("AUTH_SERVICE_URL")
	if authServiceURL == "" {
		authServiceURL = "http://localhost:8081"
	}

	client := httpclient.NewHTTPClient()

	return func(c *gin.Context) {
		// Extract token from Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.RespondWithAppError(c, sharedErrors.NewUnauthorizedError("Authorization header is required"))
			c.Abort()
			return
		}

		// Check if it's a Bearer token
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.RespondWithAppError(c, sharedErrors.NewUnauthorizedError("Invalid authorization header format"))
			c.Abort()
			return
		}

		token := parts[1]

		// Call Auth Service to validate token
		validateURL := authServiceURL + "/api/v1/auth/validate"
		req, err := http.NewRequest("GET", validateURL, nil)
		if err != nil {
			logrus.WithError(err).Error("Failed to create validation request")
			response.RespondWithAppError(c, sharedErrors.NewInternalError("Failed to validate token"))
			c.Abort()
			return
		}

		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := client.Do(req)
		if err != nil {
			logrus.WithError(err).Error("Failed to validate token with auth service")
			response.RespondWithAppError(c, sharedErrors.NewInternalError("Auth service unavailable"))
			c.Abort()
			return
		}
		defer resp.Body.Close()

		// Check response status
		if resp.StatusCode != http.StatusOK {
			response.RespondWithAppError(c, sharedErrors.NewUnauthorizedError("Invalid or expired token"))
			c.Abort()
			return
		}

		// Parse validation response
		var validateResp ValidateTokenResponse
		if err := json.NewDecoder(resp.Body).Decode(&validateResp); err != nil {
			logrus.WithError(err).Error("Failed to parse validation response")
			response.RespondWithAppError(c, sharedErrors.NewInternalError("Failed to validate token"))
			c.Abort()
			return
		}

		if !validateResp.Data.Valid {
			response.RespondWithAppError(c, sharedErrors.NewUnauthorizedError("Invalid token"))
			c.Abort()
			return
		}

		// Set user information in context
		c.Set("user_id", validateResp.Data.UserID)
		c.Set("user_email", validateResp.Data.Email)
		c.Set("user_role", validateResp.Data.Role)

		c.Next()
	}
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
