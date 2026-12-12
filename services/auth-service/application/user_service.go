package application

import (
	"errors"
	"strings"

	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"

	"github.com/vet-go/auth-service/domain"
	"github.com/vet-go/shared/auth"
	"github.com/vet-go/shared/jwt"
)

// UserService manages staff accounts and logins.
type UserService struct {
	repo domain.UserRepository
}

// NewUserService creates a new user service
func NewUserService(repo domain.UserRepository) *UserService {
	return &UserService{repo: repo}
}

// CreateUser creates a staff account with the given role (receptionist when
// none is given). Only admins reach this.
func (s *UserService) CreateUser(req domain.NewUser) (domain.User, error) {
	email := strings.TrimSpace(req.Email)
	if email == "" || strings.TrimSpace(req.Name) == "" {
		return domain.User{}, badRequest("email and name are required")
	}
	if len(req.Password) < 8 {
		return domain.User{}, badRequest("password must be at least 8 characters long")
	}
	role := req.Role
	if role == "" {
		role = auth.RoleReceptionist
	}
	if !auth.IsStaffRole(role) {
		return domain.User{}, badRequest("role must be one of admin, veterinarian, receptionist")
	}

	if _, err := s.repo.FindByEmail(email); err == nil {
		return domain.User{}, conflict("an account with this email already exists")
	} else if !errors.Is(err, domain.ErrNotFound) {
		return domain.User{}, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return domain.User{}, err
	}
	user := domain.User{Email: email, Password: string(hash), Name: strings.TrimSpace(req.Name), Role: role}
	if err := s.repo.Create(&user); err != nil {
		return domain.User{}, err
	}
	return user, nil
}

// Login checks the credentials and returns the account.
func (s *UserService) Login(email, password string) (domain.User, error) {
	invalid := unauthorized("invalid email or password")
	user, err := s.repo.FindByEmail(strings.TrimSpace(email))
	if errors.Is(err, domain.ErrNotFound) {
		return domain.User{}, invalid
	}
	if err != nil {
		return domain.User{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) != nil {
		return domain.User{}, invalid
	}
	if err := s.repo.UpdateLastLogin(user.ID); err != nil {
		logrus.WithError(err).Warn("Failed to record last login")
	}
	return user, nil
}

// Refresh issues a new token for the account behind a valid token, with
// the account's current role. A deleted account gets no new token.
func (s *UserService) Refresh(token string) (string, domain.User, error) {
	claims, err := jwt.ValidateToken(token)
	if err != nil {
		return "", domain.User{}, unauthorized("invalid or expired token")
	}
	user, err := s.repo.FindByID(claims.UserID)
	if errors.Is(err, domain.ErrNotFound) {
		return "", domain.User{}, unauthorized("account no longer exists")
	}
	if err != nil {
		return "", domain.User{}, err
	}
	newToken, err := jwt.GenerateToken(user.ID, user.Email, user.Role)
	return newToken, user, err
}

// ListUsers returns every account.
func (s *UserService) ListUsers() ([]domain.User, error) {
	return s.repo.List()
}

// GetUser returns one account.
func (s *UserService) GetUser(id uint) (domain.User, error) {
	user, err := s.repo.FindByID(id)
	return user, mapRepoErr(err)
}

// ChangeRole sets an account's role. The last admin can't be demoted. The
// new role applies from the account's next login or token refresh.
func (s *UserService) ChangeRole(id uint, role string) (domain.User, error) {
	if !auth.IsStaffRole(role) {
		return domain.User{}, badRequest("role must be one of admin, veterinarian, receptionist")
	}
	if err := s.repo.ChangeRole(id, role); err != nil {
		return domain.User{}, mapRepoErr(err)
	}
	return s.GetUser(id)
}

// DeleteUser deletes an account. Admins can't delete their own account,
// and the last admin can't be deleted.
func (s *UserService) DeleteUser(actorID, id uint) error {
	if actorID == id {
		return conflict("you can't delete your own account")
	}
	return mapRepoErr(s.repo.Delete(id))
}

// EnsureAdmin creates the first admin account at start-up. With an email,
// it creates that account as admin unless an account with that email
// already exists (it is then left as it is). Without one, it only warns
// when there is no admin, since nobody could then create accounts.
func (s *UserService) EnsureAdmin(email, password, name string) error {
	if strings.TrimSpace(email) == "" {
		admins, err := s.repo.CountByRole(auth.RoleAdmin)
		if err != nil {
			return err
		}
		if admins == 0 {
			logrus.Warn("No admin account exists and ADMIN_EMAIL is not set: nobody can create accounts")
		}
		return nil
	}

	if _, err := s.repo.FindByEmail(strings.TrimSpace(email)); err == nil {
		logrus.WithField("email", email).Info("Admin bootstrap: account already exists, leaving it unchanged")
		return nil
	} else if !errors.Is(err, domain.ErrNotFound) {
		return err
	}

	if name == "" {
		name = "Administrator"
	}
	if _, err := s.CreateUser(domain.NewUser{Email: email, Password: password, Name: name, Role: auth.RoleAdmin}); err != nil {
		return err
	}
	logrus.WithField("email", email).Info("Admin bootstrap: created admin account")
	return nil
}
