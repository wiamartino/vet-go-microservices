package utils_test

import (
	"testing"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	jwtUtils "go-vet/utils/jwt"
)

// signWith signs claims with an arbitrary key and algorithm, to simulate
// attacker-crafted tokens.
func signWith(t *testing.T, method jwtlib.SigningMethod, key interface{}, claims jwtlib.Claims) string {
	t.Helper()
	tok, err := jwtlib.NewWithClaims(method, claims).SignedString(key)
	require.NoError(t, err)
	return tok
}

// adminClaims builds attacker-chosen admin claims; a nil exp omits "exp".
func adminClaims(exp *jwtlib.NumericDate, issuer string) *jwtUtils.Claims {
	return &jwtUtils.Claims{
		UserID: 1,
		Email:  "attacker@example.com",
		Role:   "admin",
		RegisteredClaims: jwtlib.RegisteredClaims{
			ExpiresAt: exp,
			Issuer:    issuer,
		},
	}
}

func TestJWTRejectsForgedTokens(t *testing.T) {
	validExp := jwtlib.NewNumericDate(time.Now().Add(time.Hour))

	t.Run("token signed with an empty key is rejected", func(t *testing.T) {
		tok := signWith(t, jwtlib.SigningMethodHS256, []byte(""), adminClaims(validExp, "vet-go-api"))
		_, err := jwtUtils.ValidateToken(tok)
		assert.Error(t, err)
	})

	t.Run("token without expiration is rejected even with the right key", func(t *testing.T) {
		tok := signWith(t, jwtlib.SigningMethodHS256, []byte("test-secret-key-for-testing-only"), adminClaims(nil, "vet-go-api"))
		_, err := jwtUtils.ValidateToken(tok)
		assert.Error(t, err)
	})

	t.Run("token with a different issuer is rejected", func(t *testing.T) {
		tok := signWith(t, jwtlib.SigningMethodHS256, []byte("test-secret-key-for-testing-only"), adminClaims(validExp, "someone-else"))
		_, err := jwtUtils.ValidateToken(tok)
		assert.Error(t, err)
	})

	t.Run("alg=none token is rejected", func(t *testing.T) {
		tok := signWith(t, jwtlib.SigningMethodNone, jwtlib.UnsafeAllowNoneSignatureType, adminClaims(validExp, "vet-go-api"))
		_, err := jwtUtils.ValidateToken(tok)
		assert.Error(t, err)
	})

	t.Run("token signed with HS512 is rejected", func(t *testing.T) {
		tok := signWith(t, jwtlib.SigningMethodHS512, []byte("test-secret-key-for-testing-only"), adminClaims(validExp, "vet-go-api"))
		_, err := jwtUtils.ValidateToken(tok)
		assert.Error(t, err)
	})
}
