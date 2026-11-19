package conversion

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConversionsAnyCompatibility(t *testing.T) {

	//var _ ConversionAny = ConversionsAny{}
	var _ SourceAny = ConversionsAny{}
	//var _ TargetAny = ConversionsAny{}
	//var _ ListAny = &ConversionsAny{}
}

func TestConversionsAnyIntegrity(t *testing.T) {

	t.Run("Add", func(t *testing.T) {

		slices := make([]ConversionAny, 0, 2)
		slices.AddAny([]ConversionAny{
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
		})
		assert.Equal(t, len(slices), 10)
	})

	t.Run("Set", func(t *testing.T) {

		slices := make(ConversionsAny, 0, 2)
		slices.SetAny([]ConversionAny{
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
		})
		assert.Equal(t, len(slices), 10)
	})

	//t.Run("Iterate", func(t *testing.T) {
	//
	//	slices := ConversionsAny{
	//		NewStringFromInteger(),
	//		NewStringFromInteger(),
	//		NewStringFromInteger(),
	//		NewStringFromInteger(),
	//		NewStringFromInteger(),
	//		NewStringFromInteger(),
	//		NewStringFromInteger(),
	//		NewStringFromInteger(),
	//		NewStringFromInteger(),
	//		NewStringFromInteger(),
	//	}
	//
	//	t.Run("IterateAny", func(t *testing.T) {
	//
	//		i := 0
	//		for conversion := range slices.IterateAny {
	//			assert.Equal(t, conversion, slices[i])
	//			i++
	//		}
	//	})
	//
	//})

	//t.Run("ToTarget", func(t *testing.T) {
	//
	//	slices := ConversionsAny{}
	//
	//	t.Run("ToTargetAny", func(t *testing.T) {
	//		asserted, ok := slices.ToTargetAny(nil)
	//		assert.Equal(t, true, ok)
	//		assert.Equal(t, nil, asserted)
	//	})
	//})

	//t.Run("ToTarget", func(t *testing.T) {
	//
	//	slices := ConversionsAny{}
	//	assert.Equal(t, nil, slices.ZeroTargetAny())
	//})
}

func TestConversionsAny(t *testing.T) {

	t.Parallel()

	tests := []struct {
		name  string
		value any

		conversion ConversionsAny

		expectCanConvert any
		expectValue      any
		expectTarget     any
		expectOk         bool
		expectError      error
	}{
		{
			name: "success",
			conversion: ConversionsAny{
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

			result, ok, err := tc.conversion.ConvertAny(tc.value)
			assert.Equal(t, tc.expectValue, result)
			assert.Equal(t, tc.expectOk, ok)
			assert.Equal(t, tc.expectError, err)
			assert.Equal(t, tc.expectCanConvert, tc.conversion.AcceptAny(tc.value))

		})
	}
}
