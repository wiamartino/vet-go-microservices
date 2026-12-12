package domain

import (
	"errors"
	"time"
)

// User is a staff account. Accounts are created by an admin; there is no
// public sign-up.
type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Email     string    `gorm:"uniqueIndex;size:255;not null" json:"email"`
	Password  string    `gorm:"not null" json:"-"` // bcrypt hash; never serialized
	Name      string    `gorm:"size:100" json:"name"`
	Role      string    `gorm:"size:32;not null;default:'receptionist'" json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	LastLogin time.Time `json:"last_login,omitempty"`
}

// NewUser is what an admin sends to create an account.
type NewUser struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Name     string `json:"name" binding:"required,min=2,max=100"`
	Role     string `json:"role" binding:"omitempty,oneof=admin veterinarian receptionist"`
}

var (
	// ErrNotFound is returned when a user doesn't exist.
	ErrNotFound = errors.New("user not found")
	// ErrLastAdmin is returned when a change would leave no admin account.
	ErrLastAdmin = errors.New("the last admin account can't be removed or demoted")
)

// UserRepository defines the interface for user data access
type UserRepository interface {
	FindByEmail(email string) (User, error)
	FindByID(id uint) (User, error)
	List() ([]User, error)
	Create(user *User) error
	UpdateLastLogin(userID uint) error
	CountByRole(role string) (int64, error)
	// ChangeRole and Delete fail with ErrLastAdmin rather than leave the
	// system without an admin; concurrent changes are serialized.
	ChangeRole(id uint, role string) error
	Delete(id uint) error
}
