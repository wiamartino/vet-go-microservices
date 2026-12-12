package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/vet-go/shared/response"
)

// Staff roles. Accounts are created by an admin; there is no public sign-up.
const (
	// RoleAdmin can do everything, including deleting records and managing
	// accounts.
	RoleAdmin = "admin"
	// RoleVeterinarian reads everything and writes medical history,
	// appointments and allergies.
	RoleVeterinarian = "veterinarian"
	// RoleReceptionist reads everything and writes clients, pets,
	// allergies, appointments, invoices and payments.
	RoleReceptionist = "receptionist"
)

// StaffRoles are the roles of people using the API; every read needs one.
var StaffRoles = []string{RoleAdmin, RoleVeterinarian, RoleReceptionist}

// IsStaffRole reports whether role is one of StaffRoles.
func IsStaffRole(role string) bool {
	for _, r := range StaffRoles {
		if r == role {
			return true
		}
	}
	return false
}

// RequireRole lets a request through only if the user the auth middleware
// stored has one of roles: 401 if there is no authenticated user, 403 if
// the role isn't allowed. Put it after Middleware.
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, ok := c.Get(ContextUserRole)
		if !ok {
			response.RespondWithError(c, http.StatusUnauthorized, "Authentication required")
			c.Abort()
			return
		}
		for _, allowed := range roles {
			if role == allowed {
				c.Next()
				return
			}
		}
		response.RespondWithError(c, http.StatusForbidden, "Your role is not allowed to do this")
		c.Abort()
	}
}
