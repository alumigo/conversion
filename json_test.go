package conversion

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func testJsonConversionTyped[T any, V any](value V) []func([]ConversionAny) (any, bool, error) {

	return []func([]ConversionAny) (any, bool, error){
		func(anys []ConversionAny) (any, bool, error) {
			conversions := Conversions[any, T]{}
			conversions.AddAny(anys...)
			return conversions.Convert(value)
		},
		func(anys []ConversionAny) (any, bool, error) {
			conversions := Conversions[any, T]{}
			conversions.AddAny(anys...)
			return conversions.ConvertAny(value)
		},
	}
}

func TestJson(t *testing.T) {

	testCases := []struct {
		name        string
		conversions []func([]ConversionAny) (any, bool, error)

		expectValue any
		expectOk    bool
		expectError error
	}{
		{
			name:        "string",
			conversions: testJsonConversionTyped[string]("1"),
			expectValue: "1",
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "bool",
			conversions: testJsonConversionTyped[bool](true),
			expectValue: true,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "int",
			conversions: testJsonConversionTyped[int](float64(1)),
			expectValue: 1,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "int8",
			conversions: testJsonConversionTyped[int8](float64(1)),
			expectValue: int8(1),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "int16",
			conversions: testJsonConversionTyped[int16](float64(1)),
			expectValue: int16(1),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "int32",
			conversions: testJsonConversionTyped[int32](float64(1)),
			expectValue: int32(1),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "int64",
			conversions: testJsonConversionTyped[int64](float64(1)),
			expectValue: int64(1),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "uint",
			conversions: testJsonConversionTyped[uint](float64(1)),
			expectValue: uint(1),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "uint8",
			conversions: testJsonConversionTyped[uint8](float64(1)),
			expectValue: uint8(1),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "uint16",
			conversions: testJsonConversionTyped[uint16](float64(1)),
			expectValue: uint16(1),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "uint32",
			conversions: testJsonConversionTyped[uint32](float64(1)),
			expectValue: uint32(1),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "uint64",
			conversions: testJsonConversionTyped[uint64](float64(1)),
			expectValue: uint64(1),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "float32",
			conversions: testJsonConversionTyped[float32](float64(1)),
			expectValue: float32(1),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "float64",
			conversions: testJsonConversionTyped[float64](float64(1)),
			expectValue: float64(1),
			expectOk:    true,
			expectError: nil,
		},
	}

	for _, tc := range testCases {

		t.Run(tc.name, func(t *testing.T) {

			http := Json()

			for _, c := range tc.conversions {

				result, ok, err := c(http)
				assert.Equal(t, tc.expectValue, result)
				assert.Equal(t, tc.expectOk, ok)
				assert.Equal(t, tc.expectError, err)

			}

		})
	}

}
