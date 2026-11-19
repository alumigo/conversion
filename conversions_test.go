package conversion

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConversionsCompatibility(t *testing.T) {

	//var _ ConversionAny = Conversions[any, string]{}
	//var _ SourceAny = Conversions[any, string]{}
	//var _ TargetAny = Conversions[any, string]{}
	var _ Source[any] = Conversions[any, string]{}
	//var _ Target[string] = Conversions[any, string]{}
	//var _ Conversion[any, string] = Conversions[any, string]{}
	//var _ List[any, string] = &Conversions[any, string]{}
}

func TestConversionsIntegrity(t *testing.T) {

	t.Run("Add", func(t *testing.T) {

		slices := make(Conversions[any, string], 0, 2)
		slices.Add([]Conversion[any, string]{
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

		slices := make(Conversions[any, string], 0, 2)
		slices.Set([]Conversion[any, string]{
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

	t.Run("AddAny", func(t *testing.T) {

		slices := make(Conversions[any, string], 0, 2)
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

	t.Run("SetAny", func(t *testing.T) {
		slices := make(Conversions[any, string], 0, 2)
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
	//	slices := Conversions[any, string]{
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
	//	t.Run("Iterate", func(t *testing.T) {
	//
	//		i := 0
	//		for conversion := range slices.Iterate {
	//			assert.Equal(t, conversion, slices[i])
	//			i++
	//		}
	//	})
	//})

	t.Run("ToTarget", func(t *testing.T) {

		slices := Conversions[any, string]{}

		t.Run("ToTarget", func(t *testing.T) {
			asserted, ok := slices.ToTarget("")
			assert.Equal(t, true, ok)
			assert.Equal(t, "", asserted)
		})

		t.Run("ToTargetAny", func(t *testing.T) {
			asserted, ok := slices.ToTargetAny("")
			assert.Equal(t, true, ok)
			assert.Equal(t, "", asserted)
		})
	})

	//t.Run("ToTarget", func(t *testing.T) {
	//
	//	slices := Conversions[any, string]{}
	//	assert.Equal(t, "", slices.ZeroTarget())
	//	assert.Equal(t, "", slices.ZeroTargetAny())
	//})
}

func TestConversions(t *testing.T) {

	t.Parallel()

	tests := []struct {
		name  string
		value any

		conversion Conversions[any, int]

		expectCanConvert any
		expectValue      any
		expectTarget     any
		expectOk         bool
		expectError      error
	}{
		{
			name: "constructor same type",
			conversion: Conversions[any, int]{
				NewNumber[int](),
				NewWrapAnySource[string, int](NewNumberFromString[int]()),
			},
			value:            1,
			expectCanConvert: true,
			expectValue:      1,
			expectOk:         true,
			expectError:      nil,
		},
		{
			name: "constructor convert",
			conversion: Conversions[any, int]{
				NewNumber[int](),
				NewWrapAnySource[string, int](NewNumberFromString[int]()),
			},
			value:            "1",
			expectCanConvert: true,
			expectValue:      1,
			expectOk:         true,
			expectError:      nil,
		},
		{
			name: "add",
			conversion: func() Conversions[any, int] {

				result := Conversions[any, int]{}
				result.SetAny([]ConversionAny{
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
			conversion: func() Conversions[any, int] {

				result := Conversions[any, int]{}
				result.SetAny([]ConversionAny{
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

			{
				assert.Equal(t, tc.expectCanConvert, tc.conversion.Accept(tc.value))
				result, ok, err := tc.conversion.Convert(tc.value)
				assert.Equal(t, tc.expectValue, result)
				assert.Equal(t, tc.expectOk, ok)
				assert.Equal(t, tc.expectError, err)
			}
			{
				assert.Equal(t, tc.expectCanConvert, tc.conversion.AcceptAny(tc.value))
				result, ok, err := tc.conversion.ConvertAny(tc.value)
				assert.Equal(t, tc.expectValue, result)
				assert.Equal(t, tc.expectOk, ok)
				assert.Equal(t, tc.expectError, err)
			}

		})
	}
}
