package conversion

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNumberFromStringCompatibility(t *testing.T) {

	var _ ConversionAny = NewNumberFromString[int]()
	var _ SourceAny = NewNumberFromString[int]()
	var _ TargetAny = NewNumberFromString[int]()
	var _ Source[string] = NewNumberFromString[int]()
	var _ Target[int] = NewNumberFromString[int]()
	var _ Conversion[string, int] = NewNumberFromString[int]()
}

func TestNumberFromString(t *testing.T) {

	testCases := []struct {
		name        string
		conversion  ConversionAny
		value       string
		expectOk    bool
		expectError error
		expectValue any
	}{
		{
			name:        "string to int",
			conversion:  NewNumberFromString[int](),
			value:       "42",
			expectValue: 42,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "string to int8",
			conversion:  NewNumberFromString[int8](),
			value:       "42",
			expectValue: int8(42),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "string to int16",
			conversion:  NewNumberFromString[int16](),
			value:       "42",
			expectValue: int16(42),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "string to int32",
			conversion:  NewNumberFromString[int32](),
			value:       "42",
			expectValue: int32(42),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "string to int64",
			conversion:  NewNumberFromString[int64](),
			value:       "42",
			expectValue: int64(42),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "string to uint",
			conversion:  NewNumberFromString[uint](),
			value:       "42",
			expectValue: uint(42),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "string to uint8",
			conversion:  NewNumberFromString[uint8](),
			value:       "42",
			expectValue: uint8(42),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "string to uint16",
			conversion:  NewNumberFromString[uint16](),
			value:       "42",
			expectValue: uint16(42),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "string to uint32",
			conversion:  NewNumberFromString[uint32](),
			value:       "42",
			expectValue: uint32(42),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "string to uint64",
			conversion:  NewNumberFromString[uint64](),
			value:       "42",
			expectValue: uint64(42),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "string to float32",
			conversion:  NewNumberFromString[float32](),
			value:       "42.5",
			expectValue: float32(42.5),
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "string to float64",
			conversion:  NewNumberFromString[float64](),
			value:       "42.5",
			expectValue: float64(42.5),
			expectOk:    true,
			expectError: nil,
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			ok := testCase.conversion.AcceptAny(testCase.value)
			assert.Equal(t, testCase.expectOk, ok)

			if ok {

				result, ok, err := testCase.conversion.ConvertAny(testCase.value)
				assert.Equal(t, testCase.expectOk, ok)
				assert.Equal(t, testCase.expectValue, result)
				assert.Equal(t, testCase.expectError, err)
			}

		})
	}

}
