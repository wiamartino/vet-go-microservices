package jwt

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/golang-jwt/jwt"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

const (
	defaultIssuer  = "vet-go-api"
	defaultTimeout = 24 * time.Hour
)

// ErrSecretNotConfigured is returned when JWT_SECRET_KEY is not set.
// Both token generation and validation fail closed in that case.
var ErrSecretNotConfigured = errors.New("JWT_SECRET_KEY must be set in environment")

type jwtConfig struct {
	key     []byte
	issuer  string
	timeout time.Duration
}

var (
	mu     sync.RWMutex
	cfg    *jwtConfig
	envMux sync.Once
)

type Claims struct {
	UserID uint   `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.StandardClaims
}

// loadDotEnv loads a .env file once, if present.
func loadDotEnv() {
	envMux.Do(func() {
		if err := godotenv.Load(); err != nil {
			logrus.Debug("No .env file loaded for JWT configuration")
		}
	})
}

// readConfigFromEnv builds the JWT configuration from environment variables.
// It returns nil if JWT_SECRET_KEY is not set.
func readConfigFromEnv() *jwtConfig {
	secret := os.Getenv("JWT_SECRET_KEY")
	if secret == "" {
		return nil
	}

	issuer := os.Getenv("JWT_ISSUER")
	if issuer == "" {
		issuer = defaultIssuer
	}

	timeout := defaultTimeout
	if v := os.Getenv("JWT_TIMEOUT_HOURS"); v != "" {
		if hours, err := strconv.Atoi(v); err == nil && hours > 0 {
			timeout = time.Duration(hours) * time.Hour
		} else {
			logrus.Warning("Invalid JWT_TIMEOUT_HOURS, using default: 24 hours")
		}
	}

	return &jwtConfig{key: []byte(secret), issuer: issuer, timeout: timeout}
}

// getConfig returns the JWT configuration, loading it lazily on first use.
// Once a secret has been found it is cached; until then every call re-reads
// the environment so a key set after package init is still picked up.
func getConfig() (*jwtConfig, error) {
	mu.RLock()
	c := cfg
	mu.RUnlock()
	if c != nil {
		return c, nil
	}

	loadDotEnv()

	mu.Lock()
	defer mu.Unlock()
	if cfg == nil {
		cfg = readConfigFromEnv()
	}
	if cfg == nil {
		return nil, ErrSecretNotConfigured
	}
	return cfg, nil
}

// IsConfigured reports whether a JWT signing secret is available.
func IsConfigured() bool {
	_, err := getConfig()
	return err == nil
}

// GenerateToken creates a new JWT token for a user
func GenerateToken(userID uint, email string, role string) (string, error) {
	c, err := getConfig()
	if err != nil {
		return "", err
	}

	now := time.Now()
	claims := &Claims{
		UserID: userID,
		Email:  email,
		Role:   role,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: now.Add(c.timeout).Unix(),
			IssuedAt:  now.Unix(),
			Issuer:    c.issuer,
			Subject:   email,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(c.key)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return tokenString, nil
}

// ValidateToken validates a JWT token and returns the claims.
// It fails closed: if no secret is configured, every token is rejected.
func ValidateToken(tokenString string) (*Claims, error) {
	c, err := getConfig()
	if err != nil {
		return nil, err
	}

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		// Only accept the HMAC algorithm we sign with.
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return c.key, nil
	})
	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	// jwt v3 treats a missing "exp" claim as valid; we never issue such
	// tokens, so reject them rather than accept never-expiring credentials.
	if claims.ExpiresAt == 0 {
		return nil, errors.New("invalid token: missing expiration")
	}

	if claims.Issuer != c.issuer {
		return nil, errors.New("invalid token: unexpected issuer")
	}

	return claims, nil
}

// RefreshToken generates a new token with updated expiration time
func RefreshToken(tokenString string) (string, error) {
	claims, err := ValidateToken(tokenString)
	if err != nil {
		return "", err
	}

	// Generate a new token with the same user information but updated expiry
	return GenerateToken(claims.UserID, claims.Email, claims.Role)
}
