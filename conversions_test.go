package conversion

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConversions(t *testing.T) {

	t.Parallel()

	tests := []struct {
		name  string
		value any

		conversion Conversions

		expectCanConvert any
		expectValue      any
		expectTarget     any
		expectOk         bool
		expectError      error
	}{
		{
			name: "success",
			conversion: Conversions{
				NewBooleanFromNumber(),
				NewNumberFromString[int](),
			},

			value:            1,
			expectCanConvert: true,
			expectValue:      true,
			expectOk:         true,
			expectError:      nil,
		},
	}

	for _, tc := range tests {

		t.Run(tc.name, func(t *testing.T) {

			result, ok, err := tc.conversion.Convert(tc.value)
			assert.Equal(t, tc.expectValue, result)
			assert.Equal(t, tc.expectOk, ok)
			assert.Equal(t, tc.expectError, err)
			assert.Equal(t, tc.expectCanConvert, tc.conversion.CanConvert(tc.value))

		})
	}
}

func TestConversionsConversionsT(t *testing.T) {

	t.Parallel()

	conversions := Conversions{
		NewBooleanFromNumber(),
		NewNumberFromString[int](),
	}

	{
		conversionsT := conversions.ConversionsT[bool](nil)
		assert.Equal(t, 1, len(conversionsT))
		assert.Equal(t, conversionsT[0], conversions[0])
	}

	{
		conversionsT := conversions.ConversionsT[bool](nil)
		assert.Equal(t, 1, len(conversionsT))
		assert.Equal(t, conversionsT[0], conversions[0])
	}

}
