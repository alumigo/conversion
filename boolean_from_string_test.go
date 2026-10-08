package conversion

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewBooleanFromString(t *testing.T) {

	testCases := []struct {
		name        string
		value       any
		canConvert  bool
		expectValue bool
		expectOk    bool
		expectError error
	}{
		{
			name:        "string 'true' to true",
			value:       "true",
			canConvert:  true,
			expectValue: true,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "string 'TRUE' to true (case insensitive)",
			value:       "TRUE",
			canConvert:  true,
			expectValue: true,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "string 'True' to true (mixed case)",
			value:       "True",
			canConvert:  true,
			expectValue: true,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "string 'TrUe' to true (mixed case)",
			value:       "TrUe",
			canConvert:  true,
			expectValue: true,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "string '1' to true",
			value:       "1",
			canConvert:  true,
			expectValue: true,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "string 'false' to false",
			value:       "false",
			canConvert:  true,
			expectValue: false,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "string 'FALSE' to false (case insensitive)",
			value:       "FALSE",
			canConvert:  true,
			expectValue: false,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "string 'False' to false (mixed case)",
			value:       "False",
			canConvert:  true,
			expectValue: false,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "string 'FaLsE' to false (mixed case)",
			value:       "FaLsE",
			canConvert:  true,
			expectValue: false,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "string '0' to false",
			value:       "0",
			canConvert:  true,
			expectValue: false,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "invalid string",
			value:       "invalid",
			canConvert:  true,
			expectValue: false,
			expectOk:    false,
			expectError: nil,
		},
		{
			name:        "empty string",
			value:       "",
			canConvert:  true,
			expectValue: false,
			expectOk:    false,
			expectError: nil,
		},
		{
			name:        "int - not convertible",
			value:       1,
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
			name:        "nil - not convertible",
			value:       nil,
			canConvert:  false,
			expectValue: false,
			expectOk:    false,
			expectError: nil,
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			converter := NewBooleanFromStringDefault()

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
