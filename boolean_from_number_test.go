package conversion

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBooleanFromNumber(t *testing.T) {

	testCases := []struct {
		name        string
		value       any
		canConvert  bool
		expectValue bool
		expectOk    bool
		expectError error
	}{
		{
			name:        "int zero to false",
			value:       int(0),
			canConvert:  true,
			expectValue: false,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "int one to true",
			value:       int(1),
			canConvert:  true,
			expectValue: true,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "int two - invalid",
			value:       int(2),
			canConvert:  true,
			expectValue: false,
			expectOk:    false,
			expectError: nil,
		},
		{
			name:        "int negative - invalid",
			value:       int(-1),
			canConvert:  true,
			expectValue: false,
			expectOk:    false,
			expectError: nil,
		},
		{
			name:        "int8 zero",
			value:       int8(0),
			canConvert:  true,
			expectValue: false,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "int8 one",
			value:       int8(1),
			canConvert:  true,
			expectValue: true,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "int16 zero",
			value:       int16(0),
			canConvert:  true,
			expectValue: false,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "int16 one",
			value:       int16(1),
			canConvert:  true,
			expectValue: true,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "int32 zero",
			value:       int32(0),
			canConvert:  true,
			expectValue: false,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "int32 one",
			value:       int32(1),
			canConvert:  true,
			expectValue: true,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "int64 zero",
			value:       int64(0),
			canConvert:  true,
			expectValue: false,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "int64 one",
			value:       int64(1),
			canConvert:  true,
			expectValue: true,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "uint zero",
			value:       uint(0),
			canConvert:  true,
			expectValue: false,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "uint one",
			value:       uint(1),
			canConvert:  true,
			expectValue: true,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "uint8 zero",
			value:       uint8(0),
			canConvert:  true,
			expectValue: false,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "uint8 one",
			value:       uint8(1),
			canConvert:  true,
			expectValue: true,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "uint16 zero",
			value:       uint16(0),
			canConvert:  true,
			expectValue: false,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "uint16 one",
			value:       uint16(1),
			canConvert:  true,
			expectValue: true,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "uint32 zero",
			value:       uint32(0),
			canConvert:  true,
			expectValue: false,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "uint32 one",
			value:       uint32(1),
			canConvert:  true,
			expectValue: true,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "uint64 zero",
			value:       uint64(0),
			canConvert:  true,
			expectValue: false,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "uint64 one",
			value:       uint64(1),
			canConvert:  true,
			expectValue: true,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "string - not convertible",
			value:       "1",
			canConvert:  false,
			expectValue: false,
			expectOk:    false,
			expectError: nil,
		},
		{
			name:        "bool - not convertible",
			value:       true,
			canConvert:  false,
			expectValue: false,
			expectOk:    false,
			expectError: nil,
		},
		{
			name:        "float32 - not convertible",
			value:       float32(1.0),
			canConvert:  false,
			expectValue: false,
			expectOk:    false,
			expectError: nil,
		},
		{
			name:        "float64 - not convertible",
			value:       float64(1.0),
			canConvert:  false,
			expectValue: false,
			expectOk:    false,
			expectError: nil,
		},
		{
			name:        "nil - not convertible",
			value:       nil,
			canConvert:  false,
			expectValue: false,
			expectOk:    false,
			expectError: nil,
		},
		{
			name:        "struct - not convertible",
			value:       struct{}{},
			canConvert:  false,
			expectValue: false,
			expectOk:    false,
			expectError: nil,
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			converter := NewBooleanFromNumber()

			// Test CanConvert
			canConvert := converter.CanConvert(testCase.value)
			assert.Equal(t, testCase.canConvert, canConvert)

			// Test ConvertT
			result, ok, err := converter.ConvertT(testCase.value)
			assert.Equal(t, testCase.expectValue, result)
			assert.Equal(t, testCase.expectOk, ok)
			assert.Equal(t, testCase.expectError, err)

		})
	}

}
