package conversion

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConversionsAnyIntegrity(t *testing.T) {

	t.Run("Add", func(t *testing.T) {

		slices := make(ConversionsAny, 0, 2)
		slices.AddAny(
			NewStringFromInteger(),
			NewStringFromInteger(),
			NewStringFromInteger(),
			NewStringFromInteger(),
			NewStringFromInteger(),
			NewStringFromInteger(),
			NewStringFromInteger(),
			NewStringFromInteger(),
			NewStringFromInteger(),
			NewStringFromInteger(),
		)
		assert.Equal(t, len(slices), 10)
	})

	t.Run("Set", func(t *testing.T) {

		slices := make(ConversionsAny, 0, 2)
		slices.SetAny(
			NewStringFromInteger(),
			NewStringFromInteger(),
			NewStringFromInteger(),
			NewStringFromInteger(),
			NewStringFromInteger(),
			NewStringFromInteger(),
			NewStringFromInteger(),
			NewStringFromInteger(),
			NewStringFromInteger(),
			NewStringFromInteger(),
		)
		assert.Equal(t, len(slices), 10)
	})

}

func TestConversionsAny(t *testing.T) {

	t.Parallel()

	tests := []struct {
		name  string
		value any

		conversion ConversionsAny

		expectValue  any
		expectTarget any
		expectOk     bool
		expectError  error
	}{
		{
			name: "success",
			conversion: ConversionsAny{
				NewBooleanFromNumber(),
				NewNumberFromString[int](),
			},

			value:       1,
			expectValue: true,
			expectOk:    true,
			expectError: nil,
		},
	}

	for _, tc := range tests {

		t.Run(tc.name, func(t *testing.T) {

			result, ok, err := tc.conversion.ConvertAny(tc.value)
			assert.Equal(t, tc.expectValue, result)
			assert.Equal(t, tc.expectOk, ok)
			assert.Equal(t, tc.expectError, err)

		})
	}
}
