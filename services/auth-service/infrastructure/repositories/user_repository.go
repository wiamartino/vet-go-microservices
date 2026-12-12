package repositories

import (
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/vet-go/auth-service/domain"
	"github.com/vet-go/auth-service/infrastructure/database"
	"github.com/vet-go/shared/auth"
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
	err := r.db.Where("email = ?", email).First(&user).Error
	return user, notFound(err)
}

// FindByID finds a user by ID
func (r *UserRepository) FindByID(id uint) (domain.User, error) {
	var user domain.User
	err := r.db.First(&user, id).Error
	return user, notFound(err)
}

// List returns every account, oldest first.
func (r *UserRepository) List() ([]domain.User, error) {
	var users []domain.User
	err := r.db.Order("id").Find(&users).Error
	return users, err
}

// Create creates a new user
func (r *UserRepository) Create(user *domain.User) error {
	return r.db.Create(user).Error
}

// UpdateLastLogin updates the last login time
func (r *UserRepository) UpdateLastLogin(userID uint) error {
	return r.db.Model(&domain.User{}).
		Where("id = ?", userID).
		Update("last_login", time.Now()).
		Error
}

// CountByRole counts the accounts with a role.
func (r *UserRepository) CountByRole(role string) (int64, error) {
	var n int64
	err := r.db.Model(&domain.User{}).Where("role = ?", role).Count(&n).Error
	return n, err
}

// ChangeRole implements domain.UserRepository.
func (r *UserRepository) ChangeRole(id uint, role string) error {
	return r.withAdminsLocked(id, func(tx *gorm.DB, user domain.User, admins int64) error {
		if user.Role == auth.RoleAdmin && role != auth.RoleAdmin && admins <= 1 {
			return domain.ErrLastAdmin
		}
		return tx.Model(&domain.User{}).Where("id = ?", id).Update("role", role).Error
	})
}

// Delete implements domain.UserRepository.
func (r *UserRepository) Delete(id uint) error {
	return r.withAdminsLocked(id, func(tx *gorm.DB, user domain.User, admins int64) error {
		if user.Role == auth.RoleAdmin && admins <= 1 {
			return domain.ErrLastAdmin
		}
		return tx.Delete(&domain.User{}, id).Error
	})
}

// withAdminsLocked runs change in a transaction holding row locks on the
// target user and on every admin account, so two concurrent demotions or
// deletions can't both pass the "another admin remains" check.
func (r *UserRepository) withAdminsLocked(id uint, change func(tx *gorm.DB, user domain.User, admins int64) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var admins []domain.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("role = ?", auth.RoleAdmin).Order("id").Find(&admins).Error; err != nil {
			return err
		}
		var user domain.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, id).Error; err != nil {
			return notFound(err)
		}
		return change(tx, user, int64(len(admins)))
	})
}

func notFound(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.ErrNotFound
	}
	return err
}
