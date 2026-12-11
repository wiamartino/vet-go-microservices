package concurrency

import (
	"os"
	"testing"
)

// TestMain configures the JWT environment the JWT concurrency tests need,
// so the suite runs without any externally-set variables.
func TestMain(m *testing.M) {
	if os.Getenv("JWT_SECRET_KEY") == "" {
		os.Setenv("JWT_SECRET_KEY", "test-secret-key-for-concurrency-tests")
	}
	os.Exit(m.Run())
}
