package utils_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"go-vet/utils"
)

func TestValidatorMessages(t *testing.T) {
	t.Run("length messages contain the number as digits", func(t *testing.T) {
		v := utils.NewValidator()
		v.ValidateMinLength("password", "short", 8)
		v.ValidateLengthRange("name", "A", 2, 100)
		v.ValidateMaxLength("code", "abcdefghijkl", 10)

		assert.Equal(t, "password must be at least 8 characters", v.Errors["password"])
		assert.Equal(t, "name must be at least 2 characters", v.Errors["name"])
		assert.Equal(t, "code must not exceed 10 characters", v.Errors["code"])
	})

	t.Run("numeric messages contain the number as digits", func(t *testing.T) {
		v := utils.NewValidator()
		v.ValidateMinValue("amount", 0, 0.01)
		v.ValidateMaxValue("quantity", 1000, 100)

		assert.Equal(t, "amount must be at least 0.01", v.Errors["amount"])
		assert.Equal(t, "quantity must not exceed 100", v.Errors["quantity"])
	})

	t.Run("lengths count characters, not bytes", func(t *testing.T) {
		v := utils.NewValidator()
		// "José" is 4 characters but 5 bytes; "Zoë" is 3 characters, 4 bytes.
		assert.True(t, v.ValidateLengthRange("first_name", "José", 2, 4))
		assert.True(t, v.ValidateMaxLength("nick", "Zoë", 3))
		assert.False(t, v.ValidateMinLength("x", "é", 2))
	})
}
