package domain_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go-vet/domain"
)

func TestAllergyJSONIsActive(t *testing.T) {
	cases := map[string]bool{
		`{"allergen":"Pollen"}`:                   true, // omitted -> active
		`{"allergen":"Pollen","is_active":true}`:  true,
		`{"allergen":"Pollen","is_active":false}`: false, // explicit false kept
	}
	for body, want := range cases {
		var a domain.Allergy
		require.NoError(t, json.Unmarshal([]byte(body), &a), body)
		assert.Equal(t, want, a.IsActive, body)
		assert.Equal(t, "Pollen", a.Allergen, body)
	}
}
