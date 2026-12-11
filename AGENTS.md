# Agent Guidelines for vet-go

This document provides guidelines for AI coding agents working on the vet-go veterinary management system.

## Project Overview

Go-based REST API for veterinary clinic management using:
- **Framework**: Gin (HTTP web framework)
- **ORM**: GORM with PostgreSQL
- **Architecture**: Clean Architecture (Domain, Application, Infrastructure, Controllers)
- **Auth**: JWT-based authentication
- **API Docs**: Swagger/OpenAPI
- **Testing**: testify, mockery for mocks

## Build, Lint, and Test Commands

### Building
```bash
make build                    # Build binary to bin/vet-go
go build -o bin/vet-go ./main.go
```

### Running
```bash
make run                      # Run application
make run-no-auth             # Run with auth disabled (DEV ONLY)
make dev                     # Run with hot reload (requires air)
```

### Testing
```bash
# Unit tests
make test-unit               # Run all unit tests
go test ./tests/application/... ./tests/controllers/... ./tests/domain/... ./tests/middlewares/... ./tests/utils/... -v -cover

# Single test file
go test ./tests/application/user_service_test.go -v

# Single test function
go test ./tests/application/user_service_test.go -run TestUserService -v
go test ./tests/application/ -run TestUserService/Register -v

# Integration tests
make test-integration        # Run with Docker setup
make test-integration-only   # Run assuming DB is already running
go test ./tests/integration/... -v -count=1

# All tests
make test                    # Run unit + integration
make test-all               # Run all tests in ./...
go test ./... -v

# Coverage
make test-coverage          # Generate HTML coverage report
```

### Database
```bash
make docker-up              # Start test database (PostgreSQL on port 5433)
make docker-down            # Stop test database
make docker-clean           # Remove database volumes
```

### Linting & Formatting
```bash
make lint                   # Run golangci-lint (if installed)
make fmt                    # Format code with go fmt
go fmt ./...
```

### Dependencies
```bash
make deps                   # Download and tidy dependencies
go mod download
go mod tidy
```

## Code Style Guidelines

### Project Structure
```
├── domain/              # Domain entities and repository interfaces
├── application/         # Business logic services
├── infrastructure/      # Repository implementations, database
├── controllers/         # HTTP handlers (Gin)
├── middlewares/         # Auth, audit, metrics middleware
├── routes/              # Route setup
├── utils/               # Shared utilities (errors, validators, JWT)
├── config/              # Configuration
├── tests/               # All tests (application, controllers, integration, mocks)
└── main.go
```

### Import Order
Group imports in this order (separated by blank lines):
1. Standard library
2. External packages (github.com/*, gorm.io/*, etc.)
3. Internal packages (go-vet/*)

Example:
```go
import (
    "errors"
    "time"

    "github.com/gin-gonic/gin"
    "golang.org/x/crypto/bcrypt"
    "gorm.io/gorm"

    "go-vet/domain"
    "go-vet/utils"
)
```

### Naming Conventions

- **Files**: Snake case (e.g., `user_service.go`, `auth_middleware.go`)
- **Packages**: Lowercase, single word (e.g., `domain`, `application`, `controllers`)
- **Types**: PascalCase (e.g., `UserService`, `ClientRepository`)
- **Functions/Methods**: PascalCase for exported, camelCase for unexported
- **Variables**: camelCase (e.g., `userID`, `authToken`)
- **Constants**: PascalCase or UPPER_SNAKE_CASE for package-level
- **Test files**: `*_test.go` suffix
- **Mock files**: `mock_*.go` or in `tests/mocks/` directory

### Type Definitions

**Domain Entities**: Use GORM tags and JSON bindings
```go
type User struct {
    ID        uint      `gorm:"primaryKey" json:"id"`
    Email     string    `gorm:"uniqueIndex;size:255" json:"email" binding:"required,email"`
    Password  string    `json:"password,omitempty" binding:"required,min=8"`
    Name      string    `json:"name" binding:"required,min=2,max=100"`
    Role      string    `gorm:"default:'user'" json:"role" binding:"omitempty,oneof=admin user veterinarian"`
    CreatedAt time.Time `json:"created_at,omitempty"`
    UpdatedAt time.Time `json:"updated_at,omitempty"`
}
```

**Repository Interfaces**: Define in domain package
```go
type UserRepository interface {
    FindByEmail(email string) (User, error)
    Create(user User) error
    UpdateLastLogin(userID uint) error
}
```

### Error Handling

Use custom `AppError` types from `utils/errors.go`:
```go
// Creating errors
utils.NewBadRequestError("message")
utils.NewNotFoundError("resource not found")
utils.NewConflictError("already exists")
utils.NewUnauthorizedError("invalid credentials")
utils.NewInternalError("internal server error")

// Returning errors
if err != nil {
    utils.RespondWithAppError(c, utils.NewBadRequestError(err.Error()))
    return
}

// Logging errors
logrus.WithError(err).Error("Failed to register user")
```

### Validation

Use the custom `Validator` from `utils/validator.go`:
```go
validator := utils.NewValidator()
validator.ValidateEmail("email", user.Email)
validator.ValidateLengthRange("name", user.Name, 2, 100)
validator.ValidateMinLength("password", user.Password, 8)

if !validator.IsValid() {
    utils.RespondWithValidationError(c, validator.Errors)
    return
}
```

### HTTP Responses

Use standardized response helpers from `utils/response.go`:
```go
// Success responses
utils.RespondWithSuccess(c, http.StatusOK, data)
utils.RespondWithCreated(c, data)

// Error responses
utils.RespondWithError(c, http.StatusBadRequest, "message")
utils.RespondWithAppError(c, appError)
utils.RespondWithValidationError(c, validationErrors)
```

### Controller Pattern
```go
type AuthController struct {
    service *application.UserService
}

func NewAuthController(service *application.UserService) *AuthController {
    return &AuthController{service: service}
}

// @Summary Login user
// @Description Authenticate user and return JWT token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param credentials body object{email=string,password=string} true "Login credentials"
// @Success 200 {object} map[string]interface{}
// @Router /auth/login [post]
func (ctrl *AuthController) Login(c *gin.Context) {
    // Implementation
}
```

### Service Pattern
```go
type UserService struct {
    repo domain.UserRepository
}

func NewUserService(repo domain.UserRepository) *UserService {
    return &UserService{repo: repo}
}

func (s *UserService) Register(user domain.User) error {
    // Validation
    if user.Email == "" || user.Password == "" {
        return errors.New("email and password are required")
    }
    // Business logic
    // ...
}
```

### Repository Pattern
```go
type ClientRepository struct {
    db *database.DB
}

func NewClientRepository(db *database.DB) *ClientRepository {
    return &ClientRepository{db: db}
}

func (r *ClientRepository) FindByID(id uint) (domain.Client, error) {
    var client domain.Client
    if err := r.db.Preload("Pets").First(&client, id).Error; err != nil {
        return domain.Client{}, err
    }
    return client, nil
}
```

### Testing

Use table-driven tests with testify:
```go
func TestUserService(t *testing.T) {
    t.Run("Register - should successfully register a new user", func(t *testing.T) {
        // Arrange
        mockRepo := new(mocks.MockUserRepository)
        service := application.NewUserService(mockRepo)
        
        user := domain.User{
            Email:    "test@example.com",
            Password: "password123",
            Name:     "John Doe",
        }
        
        mockRepo.On("Create", mock.AnythingOfType("domain.User")).Return(nil)
        
        // Act
        err := service.Register(user)
        
        // Assert
        assert.NoError(t, err)
        mockRepo.AssertExpectations(t)
    })
}
```

## Environment Variables

See `.env.test.example` for test configuration. Key variables:
- `DB_HOST`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_PORT` - Database config
- `JWT_SECRET_KEY`, `JWT_ISSUER`, `JWT_TIMEOUT_HOURS` - JWT config
- `SERVER_PORT`, `SERVER_HOST`, `ENVIRONMENT` - Server config
- `CORS_ORIGINS` - Comma-separated allowed browser origins (empty or `*` = any origin, no credentials)
- `DISABLE_AUTH=true` - Disable auth (DEV ONLY, dangerous)
- `GO_ENV=development` - Enables DB drop/seed on startup

## Key Conventions

1. **Always use dependency injection** - Pass dependencies to constructors
2. **Return errors, don't panic** - Except for critical setup failures
3. **Use interfaces for repositories** - Defined in domain package
4. **Middleware for cross-cutting concerns** - Auth, audit, metrics
5. **Swagger comments on all endpoints** - Keep API docs updated
6. **Mock repositories for unit tests** - See `tests/mocks/`
7. **Integration tests for E2E flows** - See `tests/integration/`
8. **Use logrus for structured logging** - `logrus.WithError(err).Error("msg")`
