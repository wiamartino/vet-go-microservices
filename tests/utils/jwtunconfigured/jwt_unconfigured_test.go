// Package jwtunconfigured tests JWT behaviour when no secret is configured.
// It lives in its own package so no other test's environment setup leaks in.
package jwtunconfigured

import (
	"os"
	"testing"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	jwtUtils "go-vet/utils/jwt"
)

func TestMain(m *testing.M) {
	os.Unsetenv("JWT_SECRET_KEY")
	os.Exit(m.Run())
}

func TestJWTFailsClosedWithoutSecret(t *testing.T) {
	require.False(t, jwtUtils.IsConfigured())

	t.Run("generation fails", func(t *testing.T) {
		_, err := jwtUtils.GenerateToken(1, "a@example.com", "user")
		assert.ErrorIs(t, err, jwtUtils.ErrSecretNotConfigured)
	})

	t.Run("token forged with an empty key is rejected", func(t *testing.T) {
		claims := &jwtUtils.Claims{
			UserID: 1, Email: "attacker@example.com", Role: "admin",
			RegisteredClaims: jwtlib.RegisteredClaims{ExpiresAt: jwtlib.NewNumericDate(time.Now().Add(time.Hour)), Issuer: "vet-go-api"},
		}
		tok, err := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims).SignedString([]byte(""))
		require.NoError(t, err)

		_, err = jwtUtils.ValidateToken(tok)
		assert.ErrorIs(t, err, jwtUtils.ErrSecretNotConfigured)
	})

	t.Run("secret set later is picked up", func(t *testing.T) {
		t.Setenv("JWT_SECRET_KEY", "late-secret")
		tok, err := jwtUtils.GenerateToken(1, "a@example.com", "user")
		require.NoError(t, err)
		claims, err := jwtUtils.ValidateToken(tok)
		require.NoError(t, err)
		assert.Equal(t, uint(1), claims.UserID)
	})
}
