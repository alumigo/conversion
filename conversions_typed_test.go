package conversion

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConversionsTyped(t *testing.T) {

	t.Parallel()

	tests := []struct {
		name  string
		value any

		conversion ConversionsTyped[int]

		expectCanConvert any
		expectValue      any
		expectTarget     any
		expectOk         bool
		expectError      error
	}{
		{
			name: "constructor same type",
			conversion: ConversionsTyped[int]{
				NewNumber[int](),
				NewNumberFromString[int](),
			},

			value:            1,
			expectCanConvert: true,
			expectValue:      1,
			expectOk:         true,
			expectError:      nil,
		},
		{
			name: "constructor convert",
			conversion: ConversionsTyped[int]{
				NewNumber[int](),
				NewNumberFromString[int](),
			},

			value:            "1",
			expectCanConvert: true,
			expectValue:      1,
			expectOk:         true,
			expectError:      nil,
		},
		{
			name: "add",
			conversion: func() ConversionsTyped[int] {

				result := ConversionsTyped[int]{}
				result.AddConversions([]Conversion{

					NewNumber[int](),
					NewNumberFromString[int](),
				},
				)
				return result

			}(),

			value:            1,
			expectCanConvert: true,
			expectValue:      1,
			expectOk:         true,
			expectError:      nil,
		},
		{
			name: "set",
			conversion: func() ConversionsTyped[int] {

				result := ConversionsTyped[int]{}
				result.SetConversions([]Conversion{
					NewNumber[int](),
					NewNumberFromString[int](),
				})
				return result

			}(),

			value:            1,
			expectCanConvert: true,
			expectValue:      1,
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

func TestConversionsTypedConversions(t *testing.T) {

	t.Parallel()

	conversions := []Conversion{
		NewNumber[int](),
		NewNumberFromString[int](),
	}

	conversionsT := ConversionsTyped[int]{}
	conversionsT.SetConversions(conversions)

	assert.Equal(t, conversions, conversionsT.Conversions())
	assert.Equal(t, conversions[0], conversionsT.Conversions()[0])
	assert.Equal(t, conversions[1], conversionsT.Conversions()[1])

}
