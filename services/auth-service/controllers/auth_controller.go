package controllers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"github.com/vet-go/auth-service/application"
	"github.com/vet-go/auth-service/domain"
	"github.com/vet-go/shared/auth"
	sharedErrors "github.com/vet-go/shared/errors"
	"github.com/vet-go/shared/jwt"
	"github.com/vet-go/shared/response"
)

// AuthController handles login, token and account endpoints.
type AuthController struct {
	service *application.UserService
}

// NewAuthController creates a new auth controller
func NewAuthController(service *application.UserService) *AuthController {
	return &AuthController{service: service}
}

// @Summary Log in
// @Description Check a staff member's email and password and return a JWT carrying their role.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param credentials body object{email=string,password=string} true "Login credentials"
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /auth/login [post]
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
		respondError(c, err, "Failed to log in")
		return
	}
	token, err := jwt.GenerateToken(user.ID, user.Email, user.Role)
	if err != nil {
		respondError(c, err, "Failed to generate token")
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

// @Summary Refresh token
// @Description Exchange a valid token for a new one carrying the account's current role.
// @Tags Authentication
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /auth/refresh [post]
func (ctrl *AuthController) RefreshToken(c *gin.Context) {
	token, ok := bearer(c)
	if !ok {
		return
	}
	newToken, user, err := ctrl.service.Refresh(token)
	if err != nil {
		respondError(c, err, "Failed to refresh token")
		return
	}
	response.RespondWithOK(c, gin.H{"token": newToken, "role": user.Role})
}

// @Summary Validate token
// @Description Check a token and return the user it carries.
// @Tags Authentication
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /auth/validate [get]
func (ctrl *AuthController) ValidateToken(c *gin.Context) {
	token, ok := bearer(c)
	if !ok {
		return
	}
	claims, err := jwt.ValidateToken(token)
	if err != nil {
		response.RespondWithError(c, http.StatusUnauthorized, "Invalid or expired token")
		return
	}
	response.RespondWithOK(c, gin.H{
		"valid":   true,
		"user_id": claims.UserID,
		"email":   claims.Email,
		"role":    claims.Role,
	})
}

// @Summary List accounts
// @Tags Users
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.SuccessResponse{data=[]domain.User}
// @Failure 403 {object} response.ErrorResponse
// @Router /users [get]
func (ctrl *AuthController) ListUsers(c *gin.Context) {
	users, err := ctrl.service.ListUsers()
	if err != nil {
		respondError(c, err, "Failed to list accounts")
		return
	}
	response.RespondWithOK(c, users)
}

// @Summary Get account
// @Tags Users
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID"
// @Success 200 {object} response.SuccessResponse{data=domain.User}
// @Failure 404 {object} response.ErrorResponse
// @Router /users/{id} [get]
func (ctrl *AuthController) GetUser(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	user, err := ctrl.service.GetUser(id)
	if err != nil {
		respondError(c, err, "Failed to get account")
		return
	}
	response.RespondWithOK(c, user)
}

// @Summary Create account
// @Description Create a staff account. Role is admin, veterinarian or receptionist (default).
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param user body domain.NewUser true "Account"
// @Success 201 {object} response.SuccessResponse{data=domain.User}
// @Failure 400 {object} response.ErrorResponse
// @Failure 409 {object} response.ErrorResponse
// @Router /users [post]
func (ctrl *AuthController) CreateUser(c *gin.Context) {
	var req domain.NewUser
	if err := c.ShouldBindJSON(&req); err != nil {
		response.RespondWithError(c, http.StatusBadRequest, "Invalid request format: "+err.Error())
		return
	}
	user, err := ctrl.service.CreateUser(req)
	if err != nil {
		respondError(c, err, "Failed to create account")
		return
	}
	response.RespondWithCreated(c, user)
}

// @Summary Change account role
// @Description Takes effect at the account's next login or token refresh. The last admin can't be demoted.
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID"
// @Param role body object{role=string} true "New role"
// @Success 200 {object} response.SuccessResponse{data=domain.User}
// @Failure 404 {object} response.ErrorResponse
// @Failure 409 {object} response.ErrorResponse
// @Router /users/{id}/role [patch]
func (ctrl *AuthController) ChangeRole(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var body struct {
		Role string `json:"role" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.RespondWithError(c, http.StatusBadRequest, "Invalid request format: "+err.Error())
		return
	}
	user, err := ctrl.service.ChangeRole(id, body.Role)
	if err != nil {
		respondError(c, err, "Failed to change role")
		return
	}
	response.RespondWithOK(c, user)
}

// @Summary Delete account
// @Description Admins can't delete their own account or the last admin. Tokens already issued stay valid until they expire.
// @Tags Users
// @Security BearerAuth
// @Param id path int true "User ID"
// @Success 204
// @Failure 404 {object} response.ErrorResponse
// @Failure 409 {object} response.ErrorResponse
// @Router /users/{id} [delete]
func (ctrl *AuthController) DeleteUser(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	actorID, _ := c.Get(auth.ContextUserID)
	actor, _ := actorID.(uint)
	if err := ctrl.service.DeleteUser(actor, id); err != nil {
		respondError(c, err, "Failed to delete account")
		return
	}
	response.RespondWithNoContent(c)
}

func bearer(c *gin.Context) (string, bool) {
	scheme, token, found := strings.Cut(c.GetHeader("Authorization"), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
		response.RespondWithError(c, http.StatusUnauthorized, "Valid authorization token required")
		return "", false
	}
	return strings.TrimSpace(token), true
}

func parseID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || id == 0 {
		response.RespondWithError(c, http.StatusBadRequest, "Invalid user ID")
		return 0, false
	}
	return uint(id), true
}

// respondError answers with the status a business-rule error carries, or
// with a generic 500 (logging the cause) for anything unexpected.
func respondError(c *gin.Context, err error, internalMsg string) {
	var svcErr *application.ServiceError
	if errors.As(err, &svcErr) {
		response.RespondWithError(c, svcErr.Status, svcErr.Message)
		return
	}
	logrus.WithError(err).Error(internalMsg)
	response.RespondWithAppError(c, sharedErrors.NewInternalError(internalMsg))
}
