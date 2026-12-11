package jwt

import (
	"testing"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

const testSecret = "shared-test-secret"

func sign(t *testing.T, method jwtlib.SigningMethod, key interface{}, exp *jwtlib.NumericDate) string {
	t.Helper()
	claims := &Claims{UserID: 1, Email: "a@example.com", Role: "admin",
		RegisteredClaims: jwtlib.RegisteredClaims{ExpiresAt: exp}}
	tok, err := jwtlib.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func TestGenerateAndValidate(t *testing.T) {
	t.Setenv("JWT_SECRET_KEY", testSecret)

	tok, err := GenerateToken(7, "a@example.com", "user")
	if err != nil {
		t.Fatal(err)
	}
	claims, err := ValidateToken(tok)
	if err != nil {
		t.Fatal(err)
	}
	if claims.UserID != 7 || claims.Role != "user" || claims.ExpiresAt == nil {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestValidateRejectsUnsafeTokens(t *testing.T) {
	t.Setenv("JWT_SECRET_KEY", testSecret)
	exp := jwtlib.NewNumericDate(time.Now().Add(time.Hour))

	cases := map[string]string{
		"no expiry":         sign(t, jwtlib.SigningMethodHS256, []byte(testSecret), nil),
		"expired":           sign(t, jwtlib.SigningMethodHS256, []byte(testSecret), jwtlib.NewNumericDate(time.Now().Add(-time.Minute))),
		"wrong key":         sign(t, jwtlib.SigningMethodHS256, []byte("other"), exp),
		"HS512 not allowed": sign(t, jwtlib.SigningMethodHS512, []byte(testSecret), exp),
		"alg none":          sign(t, jwtlib.SigningMethodNone, jwtlib.UnsafeAllowNoneSignatureType, exp),
	}
	for name, tok := range cases {
		if _, err := ValidateToken(tok); err == nil {
			t.Errorf("%s: expected token to be rejected", name)
		}
	}
}

func TestValidateFailsWithoutSecret(t *testing.T) {
	t.Setenv("JWT_SECRET_KEY", "")
	tok := sign(t, jwtlib.SigningMethodHS256, []byte(""), jwtlib.NewNumericDate(time.Now().Add(time.Hour)))
	if _, err := ValidateToken(tok); err == nil {
		t.Fatal("expected rejection when JWT_SECRET_KEY is unset")
	}
}
