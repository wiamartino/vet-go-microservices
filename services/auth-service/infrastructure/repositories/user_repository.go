package repositories

import (
	"time"

	"github.com/vet-go/auth-service/domain"
	"github.com/vet-go/auth-service/infrastructure/database"
)

// UserRepository implements domain.UserRepository
type UserRepository struct {
	db *database.DB
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *database.DB) *UserRepository {
	return &UserRepository{db: db}
}

// FindByEmail finds a user by email
func (r *UserRepository) FindByEmail(email string) (domain.User, error) {
	var user domain.User
	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		return domain.User{}, err
	}
	return user, nil
}

// FindByID finds a user by ID
func (r *UserRepository) FindByID(id uint) (domain.User, error) {
	var user domain.User
	if err := r.db.First(&user, id).Error; err != nil {
		return domain.User{}, err
	}
	return user, nil
}

// Create creates a new user
func (r *UserRepository) Create(user domain.User) error {
	return r.db.Create(&user).Error
}

// UpdateLastLogin updates the last login time
func (r *UserRepository) UpdateLastLogin(userID uint) error {
	return r.db.Model(&domain.User{}).
		Where("id = ?", userID).
		Update("last_login", time.Now()).
		Error
}
