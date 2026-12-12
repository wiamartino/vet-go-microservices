package application

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/vet-go/auth-service/domain"
	"github.com/vet-go/shared/auth"
	"github.com/vet-go/shared/jwt"
)

// fakeUsers is an in-memory domain.UserRepository with the same last-admin
// rule as the real one.
type fakeUsers struct {
	rows   map[uint]domain.User
	nextID uint
}

func newFakeUsers() *fakeUsers { return &fakeUsers{rows: map[uint]domain.User{}} }

func (f *fakeUsers) FindByEmail(email string) (domain.User, error) {
	for _, u := range f.rows {
		if u.Email == email {
			return u, nil
		}
	}
	return domain.User{}, domain.ErrNotFound
}
func (f *fakeUsers) FindByID(id uint) (domain.User, error) {
	u, ok := f.rows[id]
	if !ok {
		return u, domain.ErrNotFound
	}
	return u, nil
}
func (f *fakeUsers) List() ([]domain.User, error) {
	var out []domain.User
	for _, u := range f.rows {
		out = append(out, u)
	}
	return out, nil
}
func (f *fakeUsers) Create(u *domain.User) error {
	f.nextID++
	u.ID = f.nextID
	f.rows[u.ID] = *u
	return nil
}
func (f *fakeUsers) UpdateLastLogin(id uint) error {
	u := f.rows[id]
	u.LastLogin = time.Now()
	f.rows[id] = u
	return nil
}
func (f *fakeUsers) CountByRole(role string) (int64, error) {
	var n int64
	for _, u := range f.rows {
		if u.Role == role {
			n++
		}
	}
	return n, nil
}
func (f *fakeUsers) ChangeRole(id uint, role string) error {
	u, ok := f.rows[id]
	if !ok {
		return domain.ErrNotFound
	}
	if admins, _ := f.CountByRole(auth.RoleAdmin); u.Role == auth.RoleAdmin && role != auth.RoleAdmin && admins <= 1 {
		return domain.ErrLastAdmin
	}
	u.Role = role
	f.rows[id] = u
	return nil
}
func (f *fakeUsers) Delete(id uint) error {
	u, ok := f.rows[id]
	if !ok {
		return domain.ErrNotFound
	}
	if admins, _ := f.CountByRole(auth.RoleAdmin); u.Role == auth.RoleAdmin && admins <= 1 {
		return domain.ErrLastAdmin
	}
	delete(f.rows, id)
	return nil
}

func requireStatus(t *testing.T, err error, status int) {
	t.Helper()
	var svcErr *ServiceError
	if !errors.As(err, &svcErr) || svcErr.Status != status {
		t.Fatalf("got %v, want ServiceError with status %d", err, status)
	}
}

// check turns (value, error) results into values, failing the test on error.
type check struct{ t *testing.T }

func (c check) user(u domain.User, err error) domain.User {
	c.t.Helper()
	if err != nil {
		c.t.Fatalf("unexpected error: %v", err)
	}
	return u
}

func (c check) str(v string, err error) string {
	c.t.Helper()
	if err != nil {
		c.t.Fatalf("unexpected error: %v", err)
	}
	return v
}

func (c check) claims(v *jwt.Claims, err error) *jwt.Claims {
	c.t.Helper()
	if err != nil {
		c.t.Fatalf("unexpected error: %v", err)
	}
	return v
}

func newUser(email, role string) domain.NewUser {
	return domain.NewUser{Email: email, Password: "password123", Name: "Staff Member", Role: role}
}

func TestCreateUserRolesAndValidation(t *testing.T) {
	ok := check{t}
	svc := NewUserService(newFakeUsers())

	u := ok.user(svc.CreateUser(newUser("r@clinic.test", "")))
	if u.Role != auth.RoleReceptionist {
		t.Fatalf("default role = %q, want receptionist", u.Role)
	}
	if v := ok.user(svc.CreateUser(newUser("v@clinic.test", auth.RoleVeterinarian))); v.Role != auth.RoleVeterinarian {
		t.Fatalf("role = %q", v.Role)
	}

	_, err := svc.CreateUser(newUser("x@clinic.test", "user"))
	requireStatus(t, err, http.StatusBadRequest)
	_, err = svc.CreateUser(newUser("x@clinic.test", "service"))
	requireStatus(t, err, http.StatusBadRequest)
	_, err = svc.CreateUser(domain.NewUser{Email: "x@clinic.test", Password: "short", Name: "X Y"})
	requireStatus(t, err, http.StatusBadRequest)
	_, err = svc.CreateUser(newUser("r@clinic.test", ""))
	requireStatus(t, err, http.StatusConflict)
}

func TestPasswordIsHashedAndNeverSerialized(t *testing.T) {
	ok := check{t}
	svc := NewUserService(newFakeUsers())
	u := ok.user(svc.CreateUser(newUser("r@clinic.test", "")))
	if u.Password == "password123" || u.Password == "" {
		t.Fatal("password stored in clear or not at all")
	}
	b, _ := json.Marshal(u)
	if strings.Contains(string(b), "password") || strings.Contains(string(b), u.Password) {
		t.Fatalf("account JSON exposes the password: %s", b)
	}
}

func TestLogin(t *testing.T) {
	ok := check{t}
	repo := newFakeUsers()
	svc := NewUserService(repo)
	ok.user(svc.CreateUser(newUser("r@clinic.test", "")))

	_, err := svc.Login("r@clinic.test", "wrong-password")
	requireStatus(t, err, http.StatusUnauthorized)
	_, err = svc.Login("nobody@clinic.test", "password123")
	requireStatus(t, err, http.StatusUnauthorized)
	u := ok.user(svc.Login("r@clinic.test", "password123"))
	if stored := ok.user(repo.FindByID(u.ID)); stored.LastLogin.IsZero() {
		t.Fatal("last login not recorded")
	}
}

func TestLastAdminCannotBeDemotedOrDeleted(t *testing.T) {
	ok := check{t}
	svc := NewUserService(newFakeUsers())
	admin := ok.user(svc.CreateUser(newUser("a@clinic.test", auth.RoleAdmin)))
	staff := ok.user(svc.CreateUser(newUser("r@clinic.test", "")))

	_, err := svc.ChangeRole(admin.ID, auth.RoleReceptionist)
	requireStatus(t, err, http.StatusConflict)
	requireStatus(t, svc.DeleteUser(staff.ID, admin.ID), http.StatusConflict)

	// With a second admin, the first can be demoted.
	ok.user(svc.ChangeRole(staff.ID, auth.RoleAdmin))
	if u := ok.user(svc.ChangeRole(admin.ID, auth.RoleVeterinarian)); u.Role != auth.RoleVeterinarian {
		t.Fatalf("role = %q", u.Role)
	}

	_, err = svc.ChangeRole(admin.ID, "superuser")
	requireStatus(t, err, http.StatusBadRequest)
	_, err = svc.ChangeRole(999, auth.RoleAdmin)
	requireStatus(t, err, http.StatusNotFound)
}

func TestAdminCannotDeleteOwnAccount(t *testing.T) {
	ok := check{t}
	svc := NewUserService(newFakeUsers())
	a := ok.user(svc.CreateUser(newUser("a@clinic.test", auth.RoleAdmin)))
	b := ok.user(svc.CreateUser(newUser("b@clinic.test", auth.RoleAdmin)))
	staff := ok.user(svc.CreateUser(newUser("r@clinic.test", "")))

	requireStatus(t, svc.DeleteUser(a.ID, a.ID), http.StatusConflict)
	if err := svc.DeleteUser(a.ID, b.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteUser(a.ID, staff.ID); err != nil {
		t.Fatal(err)
	}
	requireStatus(t, svc.DeleteUser(a.ID, staff.ID), http.StatusNotFound)
}

func TestRefreshUsesCurrentRoleAndRefusesDeletedAccounts(t *testing.T) {
	ok := check{t}
	t.Setenv("JWT_SECRET_KEY", "auth-service-test-secret")
	svc := NewUserService(newFakeUsers())
	admin := ok.user(svc.CreateUser(newUser("a@clinic.test", auth.RoleAdmin)))
	staff := ok.user(svc.CreateUser(newUser("r@clinic.test", "")))
	oldToken := ok.str(jwt.GenerateToken(staff.ID, staff.Email, staff.Role))

	ok.user(svc.ChangeRole(staff.ID, auth.RoleVeterinarian))
	token, user, err := svc.Refresh(oldToken)
	if err != nil {
		t.Fatal(err)
	}
	claims := ok.claims(jwt.ValidateToken(token))
	if user.Role != auth.RoleVeterinarian || claims.Role != auth.RoleVeterinarian {
		t.Fatalf("refreshed role = %q / %q, want veterinarian", user.Role, claims.Role)
	}

	if err := svc.DeleteUser(admin.ID, staff.ID); err != nil {
		t.Fatal(err)
	}
	_, _, err = svc.Refresh(oldToken)
	requireStatus(t, err, http.StatusUnauthorized)
	_, _, err = svc.Refresh("not-a-token")
	requireStatus(t, err, http.StatusUnauthorized)
}

func TestEnsureAdminCreatesFirstAdminOnce(t *testing.T) {
	ok := check{t}
	repo := newFakeUsers()
	svc := NewUserService(repo)

	if err := svc.EnsureAdmin("", "", ""); err != nil {
		t.Fatal(err) // no settings, no admin: only a warning
	}
	if err := svc.EnsureAdmin("boss@clinic.test", "password123", ""); err != nil {
		t.Fatal(err)
	}
	if err := svc.EnsureAdmin("boss@clinic.test", "another-password", ""); err != nil {
		t.Fatal(err)
	}
	if len(repo.rows) != 1 {
		t.Fatalf("%d accounts, want 1", len(repo.rows))
	}
	admin := ok.user(repo.FindByEmail("boss@clinic.test"))
	if admin.Role != auth.RoleAdmin || admin.Name != "Administrator" {
		t.Fatalf("bootstrap account: %+v", admin)
	}
	if _, err := svc.Login("boss@clinic.test", "password123"); err != nil {
		t.Fatal("a restart with other settings must not change the existing account")
	}

	// An existing account with that email is left alone, not promoted.
	ok.user(svc.CreateUser(newUser("r@clinic.test", "")))
	if err := svc.EnsureAdmin("r@clinic.test", "password123", ""); err != nil {
		t.Fatal(err)
	}
	if u := ok.user(repo.FindByEmail("r@clinic.test")); u.Role != auth.RoleReceptionist {
		t.Fatalf("existing account was changed to %q", u.Role)
	}

	if err := svc.EnsureAdmin("bad@clinic.test", "short", ""); err == nil {
		t.Fatal("a too-short admin password must fail start-up")
	}
}
