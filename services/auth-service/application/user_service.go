package application

import (
	"errors"
	"time"

	"github.com/vet-go/auth-service/domain"
	"golang.org/x/crypto/bcrypt"
)

// UserService handles business logic for users
type UserService struct {
	repo domain.UserRepository
}

// NewUserService creates a new user service
func NewUserService(repo domain.UserRepository) *UserService {
	return &UserService{repo: repo}
}

// Register creates a new user with hashed password
func (s *UserService) Register(user domain.User) error {
	// Input validation
	if user.Email == "" || user.Password == "" {
		return errors.New("email and password are required")
	}

	// Check if password meets minimum requirements
	if len(user.Password) < 8 {
		return errors.New("password must be at least 8 characters long")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.Password = string(hashedPassword)
	// Never trust client-supplied identity or privilege fields on self-registration:
	// public sign-ups always get the least-privileged role. Elevated roles must be
	// granted out of band (e.g. by an administrator or the seed data).
	user.ID = 0
	user.Role = "user"
	user.LastLogin = time.Time{}
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	return s.repo.Create(user)
}

// Login authenticates a user
func (s *UserService) Login(email, password string) (domain.User, error) {
	// Input validation
	if email == "" || password == "" {
		return domain.User{}, errors.New("email and password are required")
	}

	user, err := s.repo.FindByEmail(email)
	if err != nil {
		return domain.User{}, errors.New("invalid email or password")
	}

	// Verify password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return domain.User{}, errors.New("invalid email or password")
	}

	// Update last login time
	if err := s.repo.UpdateLastLogin(user.ID); err != nil {
		// Log this error but don't return it to the user
	}

	return user, nil
}

// FindByEmail finds a user by email
func (s *UserService) FindByEmail(email string) (domain.User, error) {
	return s.repo.FindByEmail(email)
}

// FindByID finds a user by ID
func (s *UserService) FindByID(id uint) (domain.User, error) {
	return s.repo.FindByID(id)
}
