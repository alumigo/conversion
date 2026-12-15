package conversion

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func testHttpConversionTyped[T any]() []func([]ConversionAny) (any, bool, error) {

	return []func([]ConversionAny) (any, bool, error){
		// http style
		func(anys []ConversionAny) (any, bool, error) {
			conversions := Conversions[any, T]{}
			conversions.AddAny(anys...)
			return conversions.Convert([]string{"1"})
		},
		// http style
		func(anys []ConversionAny) (any, bool, error) {
			conversions := Conversions[any, T]{}
			conversions.AddAny(anys...)
			return conversions.ConvertAny([]string{"1"})
		},
		// normal
		func(anys []ConversionAny) (any, bool, error) {
			conversions := Conversions[any, T]{}
			conversions.AddAny(anys...)
			return conversions.Convert("1")
		},
		// normal
		func(anys []ConversionAny) (any, bool, error) {
			conversions := Conversions[any, T]{}
			conversions.AddAny(anys...)
			return conversions.ConvertAny("1")
		},
	}
}

func TestHttp(t *testing.T) {

	testCases := []struct {
		name        string
		conversions []func([]ConversionAny) (any, bool, error)

		expectValue any
		expectOk    bool
		expectError error
	}{
		{
			name:        "string",
			conversions: testHttpConversionTyped[string](),
			expectValue: "1",
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "bool",
			conversions: testHttpConversionTyped[bool](),
			expectValue: true,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "int",
			conversions: testHttpConversionTyped[int](),
			expectValue: 1,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "int8",
			conversions: testHttpConversionTyped[int8](),
			expectValue: int8(1),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "int16",
			conversions: testHttpConversionTyped[int16](),
			expectValue: int16(1),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "int32",
			conversions: testHttpConversionTyped[int32](),
			expectValue: int32(1),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "int64",
			conversions: testHttpConversionTyped[int64](),
			expectValue: int64(1),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "uint",
			conversions: testHttpConversionTyped[uint](),
			expectValue: uint(1),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "uint8",
			conversions: testHttpConversionTyped[uint8](),
			expectValue: uint8(1),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "uint16",
			conversions: testHttpConversionTyped[uint16](),
			expectValue: uint16(1),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "uint32",
			conversions: testHttpConversionTyped[uint32](),
			expectValue: uint32(1),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "uint64",
			conversions: testHttpConversionTyped[uint64](),
			expectValue: uint64(1),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "float32",
			conversions: testHttpConversionTyped[float32](),
			expectValue: float32(1),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "float64",
			conversions: testHttpConversionTyped[float64](),
			expectValue: float64(1),
			expectOk:    true,
			expectError: nil,
		},
	}

	for _, tc := range testCases {

		t.Run(tc.name, func(t *testing.T) {

			http := Http()

			for _, c := range tc.conversions {

				result, ok, err := c(http)
				assert.Equal(t, tc.expectValue, result)
				assert.Equal(t, tc.expectOk, ok)
				assert.Equal(t, tc.expectError, err)

			}

		})
	}

}
