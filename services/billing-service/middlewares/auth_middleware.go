package middlewares

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// UserClaims represents the user information extracted from the validated token
type UserClaims struct {
	UserID uint   `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
}

// ValidateTokenResponse represents the response from auth service token validation
type ValidateTokenResponse struct {
	Valid  bool       `json:"valid"`
	Claims UserClaims `json:"claims"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// AuthMiddleware validates JWT tokens by calling the Auth Service
func AuthMiddleware() gin.HandlerFunc {
	authServiceURL := os.Getenv("AUTH_SERVICE_URL")
	if authServiceURL == "" {
		authServiceURL = "http://localhost:8081"
	}

	return func(c *gin.Context) {
		// Extract token from Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Success: false,
				Message: "Authorization header is required",
			})
			c.Abort()
			return
		}

		// Check if it's a Bearer token
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Success: false,
				Message: "Invalid authorization header format",
			})
			c.Abort()
			return
		}

		token := parts[1]

		// Call Auth Service to validate token
		validateURL := authServiceURL + "/api/v1/auth/validate"
		req, err := http.NewRequest("GET", validateURL, nil)
		if err != nil {
			logrus.WithError(err).Error("Failed to create validation request")
			c.JSON(http.StatusInternalServerError, ErrorResponse{
				Success: false,
				Message: "Failed to validate token",
			})
			c.Abort()
			return
		}

		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			logrus.WithError(err).Error("Failed to validate token with auth service")
			c.JSON(http.StatusInternalServerError, ErrorResponse{
				Success: false,
				Message: "Auth service unavailable",
			})
			c.Abort()
			return
		}
		defer resp.Body.Close()

		// Check response status
		if resp.StatusCode != http.StatusOK {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Success: false,
				Message: "Invalid or expired token",
			})
			c.Abort()
			return
		}

		// Parse validation response
		var validateResp ValidateTokenResponse
		if err := json.NewDecoder(resp.Body).Decode(&validateResp); err != nil {
			logrus.WithError(err).Error("Failed to parse validation response")
			c.JSON(http.StatusInternalServerError, ErrorResponse{
				Success: false,
				Message: "Failed to validate token",
			})
			c.Abort()
			return
		}

		if !validateResp.Valid {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Success: false,
				Message: "Invalid token",
			})
			c.Abort()
			return
		}

		// Set user information in context
		c.Set("user_id", validateResp.Claims.UserID)
		c.Set("user_email", validateResp.Claims.Email)
		c.Set("user_role", validateResp.Claims.Role)

		c.Next()
	}
}

// RequireRole checks if the authenticated user has one of the required roles
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("user_role")
		if !exists {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Success: false,
				Message: "User role not found",
			})
			c.Abort()
			return
		}

		roleStr, ok := userRole.(string)
		if !ok {
			c.JSON(http.StatusInternalServerError, ErrorResponse{
				Success: false,
				Message: "Invalid user role",
			})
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

		c.JSON(http.StatusForbidden, ErrorResponse{
			Success: false,
			Message: "Insufficient permissions",
		})
		c.Abort()
	}
}
