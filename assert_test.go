package conversion

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAssertCompatibility(t *testing.T) {

	var _ ConversionAny = NewAssert[bool]()
	var _ SourceAny = NewAssert[bool]()
	var _ TargetAny = NewAssert[bool]()
	var _ Source[any] = NewAssert[bool]()
	var _ Target[bool] = NewAssert[bool]()
	var _ Conversion[any, bool] = NewAssert[bool]()
}

func TestAssertIntegrity(t *testing.T) {

	result := NewAssert[bool]()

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

func TestAssertTarget(t *testing.T) {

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

			result := NewAssert[bool]()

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

func TestAssertConvert(t *testing.T) {

	testCases := []struct {
		name        string
		value       any
		canConvert  bool
		expectValue bool
		expectOk    bool
		expectError error
	}{
		{
			name:        "bool true",
			value:       true,
			canConvert:  true,
			expectValue: true,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "bool false",
			value:       false,
			canConvert:  true,
			expectValue: false,
			expectOk:    true,
			expectError: nil,
		},
		{
			name:        "int",
			value:       1,
			canConvert:  false,
			expectValue: false,
			expectOk:    false,
			expectError: nil,
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			converter := NewAssert[bool]()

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
