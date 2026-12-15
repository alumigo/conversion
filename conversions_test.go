package conversion

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConversionsIntegrity(t *testing.T) {

	t.Run("Add", func(t *testing.T) {

		slices := make(Conversions[any, string], 0, 2)
		slices.Add(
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

		slices := make(Conversions[any, string], 0, 2)
		slices.Set(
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

	t.Run("AddAny", func(t *testing.T) {

		slices := make(Conversions[any, string], 0, 2)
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

	t.Run("SetAny", func(t *testing.T) {
		slices := make(Conversions[any, string], 0, 2)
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

func TestConversions(t *testing.T) {

	t.Parallel()

	tests := []struct {
		name  string
		value any

		conversion Conversions[any, int]

		expectValue  any
		expectTarget any
		expectOk     bool
		expectError  error
	}{
		{
			name: "constructor same type",
			conversion: Conversions[any, int]{
				NewNumber[int](),
				NewWrapAnySource[string, int](NewNumberFromString[int]()),
			},
			value:       1,
			expectValue: 1,
			expectOk:    true,
			expectError: nil,
		},
		{
			name: "constructor convert",
			conversion: Conversions[any, int]{
				NewNumber[int](),
				NewWrapAnySource[string, int](NewNumberFromString[int]()),
			},
			value:       "1",
			expectValue: 1,
			expectOk:    true,
			expectError: nil,
		},
		{
			name: "add",
			conversion: func() Conversions[any, int] {

				result := Conversions[any, int]{}
				result.SetAny(
					NewNumber[int](),
					NewNumberFromString[int](),
				)
				return result

			}(),

			value:       1,
			expectValue: 1,
			expectOk:    true,
			expectError: nil,
		},
		{
			name: "set",
			conversion: func() Conversions[any, int] {

				result := Conversions[any, int]{}
				result.SetAny(
					NewNumber[int](),
					NewNumberFromString[int](),
				)
				return result

			}(),

			value:       1,
			expectValue: 1,
			expectOk:    true,
			expectError: nil,
		},
	}

	for _, tc := range tests {

		t.Run(tc.name, func(t *testing.T) {

			{
				result, ok, err := tc.conversion.Convert(tc.value)
				assert.Equal(t, tc.expectValue, result)
				assert.Equal(t, tc.expectOk, ok)
				assert.Equal(t, tc.expectError, err)
			}
			{
				result, ok, err := tc.conversion.ConvertAny(tc.value)
				assert.Equal(t, tc.expectValue, result)
				assert.Equal(t, tc.expectOk, ok)
				assert.Equal(t, tc.expectError, err)
			}

		})
	}
}
