package conversion

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBooleanFromNumberCompatibility(t *testing.T) {

	var _ ConversionAny = NewBooleanFromNumber()
	var _ SourceAny = NewBooleanFromNumber()
	var _ TargetAny = NewBooleanFromNumber()
	var _ Source[any] = NewBooleanFromNumber()
	var _ Target[bool] = NewBooleanFromNumber()
	var _ Conversion[any, bool] = NewBooleanFromNumber()
}

func TestBooleanFromNumberIntegrity(t *testing.T) {

	result := NewBooleanFromNumber()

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

func TestBooleanFromNumberTarget(t *testing.T) {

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

			result := NewBooleanFromNumber()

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

func TestBooleanFromNumberConvert(t *testing.T) {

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
			canConvert := converter.AcceptAny(testCase.value)
			assert.Equal(t, testCase.canConvert, canConvert)

			canConvert = converter.Accept(testCase.value)
			assert.Equal(t, testCase.canConvert, canConvert)

			// Test ConvertT
			result, ok, err := converter.ConvertAny(testCase.value)
			assert.Equal(t, testCase.expectValue, result)
			assert.Equal(t, testCase.expectOk, ok)
			assert.Equal(t, testCase.expectError, err)

			result, ok, err = converter.Convert(testCase.value)
			assert.Equal(t, testCase.expectValue, result)
			assert.Equal(t, testCase.expectOk, ok)
			assert.Equal(t, testCase.expectError, err)

		})
	}

}
