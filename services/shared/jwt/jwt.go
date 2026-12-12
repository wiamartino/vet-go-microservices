package jwt

import (
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims represents JWT claims
type Claims struct {
	UserID uint   `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// GenerateToken creates a new JWT token, valid for JWT_TIMEOUT_HOURS
// (24 by default).
func GenerateToken(userID uint, email, role string) (string, error) {
	timeout := 24 // default 24 hours
	if t, err := strconv.Atoi(os.Getenv("JWT_TIMEOUT_HOURS")); err == nil && t > 0 {
		timeout = t
	}
	return GenerateTokenFor(userID, email, role, time.Duration(timeout)*time.Hour)
}

// GenerateTokenFor creates a JWT token valid for the given duration, signed
// with JWT_SECRET_KEY.
func GenerateTokenFor(userID uint, email, role string, validFor time.Duration) (string, error) {
	secretKey := os.Getenv("JWT_SECRET_KEY")
	if secretKey == "" {
		return "", errors.New("JWT_SECRET_KEY not set")
	}

	issuer := os.Getenv("JWT_ISSUER")
	if issuer == "" {
		issuer = "vet-go"
	}

	now := time.Now()
	claims := &Claims{
		UserID: userID,
		Email:  email,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(validFor)),
			Issuer:    issuer,
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secretKey))
}

// ValidateToken validates a JWT token with the JWT_SECRET_KEY from the
// environment and returns its claims.
func ValidateToken(tokenString string) (*Claims, error) {
	secretKey := os.Getenv("JWT_SECRET_KEY")
	if secretKey == "" {
		return nil, errors.New("JWT_SECRET_KEY not set")
	}
	return ParseToken(tokenString, secretKey)
}

// ParseToken validates a JWT token signed with secretKey and returns its
// claims. It accepts only HS256 tokens that carry an expiry.
func ParseToken(tokenString, secretKey string) (*Claims, error) {
	if secretKey == "" {
		return nil, errors.New("empty JWT secret")
	}

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims,
		func(*jwt.Token) (interface{}, error) { return []byte(secretKey), nil },
		// Only accept the algorithm we sign with (rejects "none", RS*, HS384...).
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		// Reject tokens without "exp" rather than treating them as never expiring.
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}

// RefreshToken generates a new token from an existing valid token
func RefreshToken(tokenString string) (string, error) {
	claims, err := ValidateToken(tokenString)
	if err != nil {
		return "", err
	}

	return GenerateToken(claims.UserID, claims.Email, claims.Role)
}
