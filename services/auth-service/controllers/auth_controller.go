package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/vet-go/auth-service/application"
	"github.com/vet-go/auth-service/domain"
	"github.com/vet-go/shared/errors"
	"github.com/vet-go/shared/jwt"
	"github.com/vet-go/shared/response"
)

// AuthController handles authentication endpoints
type AuthController struct {
	service *application.UserService
}

// NewAuthController creates a new auth controller
func NewAuthController(service *application.UserService) *AuthController {
	return &AuthController{service: service}
}

// Register creates a new user account
func (ctrl *AuthController) Register(c *gin.Context) {
	var user domain.User
	if err := c.ShouldBindJSON(&user); err != nil {
		response.RespondWithError(c, http.StatusBadRequest, "Invalid request format: "+err.Error())
		return
	}

	// Check if email already exists
	if _, err := ctrl.service.FindByEmail(user.Email); err == nil {
		response.RespondWithAppError(c, errors.NewConflictError("Email is already registered"))
		return
	}

	// Register user
	if err := ctrl.service.Register(user); err != nil {
		logrus.WithError(err).Error("Failed to register user")
		response.RespondWithAppError(c, errors.NewBadRequestError(err.Error()))
		return
	}

	response.RespondWithCreated(c, gin.H{
		"message": "User registered successfully",
	})
}

// Login authenticates a user and returns JWT token
func (ctrl *AuthController) Login(c *gin.Context) {
	var credentials struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&credentials); err != nil {
		response.RespondWithError(c, http.StatusBadRequest, "Invalid request format: "+err.Error())
		return
	}

	user, err := ctrl.service.Login(credentials.Email, credentials.Password)
	if err != nil {
		response.RespondWithAppError(c, errors.NewUnauthorizedError("Invalid email or password"))
		return
	}

	// Generate JWT token
	token, err := jwt.GenerateToken(user.ID, user.Email, user.Role)
	if err != nil {
		logrus.WithError(err).Error("Failed to generate token")
		response.RespondWithAppError(c, errors.NewInternalError("Authentication failed"))
		return
	}

	response.RespondWithOK(c, gin.H{
		"token":      token,
		"user_id":    user.ID,
		"email":      user.Email,
		"name":       user.Name,
		"role":       user.Role,
		"created_at": user.CreatedAt,
	})
}

// RefreshToken generates a new token
func (ctrl *AuthController) RefreshToken(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" || len(authHeader) < 8 || authHeader[:7] != "Bearer " {
		response.RespondWithError(c, http.StatusUnauthorized, "Valid authorization token required")
		return
	}

	tokenString := authHeader[7:]
	newToken, err := jwt.RefreshToken(tokenString)
	if err != nil {
		response.RespondWithError(c, http.StatusUnauthorized, "Invalid token: "+err.Error())
		return
	}

	response.RespondWithOK(c, gin.H{
		"token": newToken,
	})
}

// ValidateToken validates a JWT token (for other services)
func (ctrl *AuthController) ValidateToken(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" || len(authHeader) < 8 || authHeader[:7] != "Bearer " {
		response.RespondWithError(c, http.StatusUnauthorized, "Valid authorization token required")
		return
	}

	tokenString := authHeader[7:]
	claims, err := jwt.ValidateToken(tokenString)
	if err != nil {
		response.RespondWithError(c, http.StatusUnauthorized, "Invalid token: "+err.Error())
		return
	}

	response.RespondWithOK(c, gin.H{
		"valid":   true,
		"user_id": claims.UserID,
		"email":   claims.Email,
		"role":    claims.Role,
	})
}
