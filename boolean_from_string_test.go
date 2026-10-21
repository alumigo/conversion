package conversion

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBooleanFromStringCompatibility(t *testing.T) {

	var _ ConversionAny = NewBooleanFromStringDefault()
	var _ SourceAny = NewBooleanFromStringDefault()
	var _ Source[string] = NewBooleanFromStringDefault()
	var _ TargetAny = NewBooleanFromStringDefault()
	var _ Target[bool] = NewBooleanFromStringDefault()
	var _ Conversion[string, bool] = NewBooleanFromStringDefault()
}

func TestBooleanFromStringIntegrity(t *testing.T) {

	result := NewBooleanFromStringDefault()

	{
		iterate := slices.Collect(result.IterateAny)
		assert.Equal(t, 1, len(iterate))
		assert.Equal(t, result, iterate[0])

	}
	{
		iterate := slices.Collect(result.Iterate)
		assert.Equal(t, 1, len(iterate))
		assert.Equal(t, result, iterate[0])
	}

	{
		assert.Equal(t, false, result.ZeroTarget())
		assert.Equal(t, false, result.ZeroTargetAny())
	}
}

func TestBooleanFromStringAssert(t *testing.T) {

	testCases := []struct {
		name           string
		value          any
		expectValue    bool
		expectValueAny any
		expectOk       bool
	}{
		{
			name:           "true",
			value:          true,
			expectValue:    true,
			expectValueAny: true,
			expectOk:       true,
		},
		{
			name:           "false",
			value:          false,
			expectValue:    false,
			expectValueAny: false,
			expectOk:       true,
		},
		{
			name:           "1",
			value:          1,
			expectValue:    false,
			expectValueAny: false,
			expectOk:       false,
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			result := NewBooleanFromStringDefault()

			{
				converted, ok := result.ToTarget(testCase.value)
				assert.Equal(t, testCase.expectOk, ok)
				assert.Equal(t, testCase.expectValue, converted)
			}

			{
				converted, ok := result.ToTargetAny(testCase.value)
				assert.Equal(t, testCase.expectOk, ok)
				assert.Equal(t, testCase.expectValueAny, converted)
			}

		})
	}

}

func TestBooleanFromString(t *testing.T) {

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
			canConvert := converter.AcceptAny(testCase.value)
			assert.Equal(t, testCase.canConvert, canConvert)

			// Test ConvertT
			result, ok, err := converter.ConvertAny(testCase.value)
			assert.Equal(t, testCase.expectValue, result)
			assert.Equal(t, testCase.expectOk, ok)
			assert.Equal(t, testCase.expectError, err)

		})
	}

}
