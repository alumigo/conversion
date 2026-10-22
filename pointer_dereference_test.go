package conversion

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPointerDereferenceCompatibility(t *testing.T) {

	var _ ConversionAny = NewPointerDereference[any, string](NewWrapAnySource[*string, *string](NewPassthru[*string]()))
	var _ SourceAny = NewPointerDereference[any, string](NewWrapAnySource[*string, *string](NewPassthru[*string]()))
	var _ TargetAny = NewPointerDereference[any, string](NewWrapAnySource[*string, *string](NewPassthru[*string]()))
	var _ Source[any] = NewPointerDereference[any, string](NewWrapAnySource[*string, *string](NewPassthru[*string]()))
	var _ Target[string] = NewPointerDereference[any, string](NewWrapAnySource[*string, *string](NewPassthru[*string]()))
	var _ Conversion[any, string] = NewPointerDereference[any, string](NewWrapAnySource[*string, *string](NewPassthru[*string]()))
}

func TestPointerDereferenceIntegrity(t *testing.T) {

	result := NewPointerDereference[any, string](NewWrapAnySource[*string, *string](NewPassthru[*string]()))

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
		assert.Equal(t, "", result.ZeroTarget())
		assert.Equal(t, "", result.ZeroTargetAny())
	}
}

func TestPointerDereferenceTarget(t *testing.T) {

	testCases := []struct {
		name  string
		value any

		expectValue    any
		expectValueAny any
		expectOk       bool
	}{
		{
			name:           "*string",
			value:          "abc",
			expectValue:    "abc",
			expectValueAny: "abc",
			expectOk:       true,
		},
		{
			name:           "*int",
			value:          1,
			expectValue:    "",
			expectValueAny: "",
			expectOk:       false,
			//},
			//{
			//	name:           "1",
			//	value:          1,
			//	expectValue:    false,
			//	expectValueAny: false,
			//	expectOk:       false,
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			result := NewPointerDereference[any, string](NewWrapAnySource[*string, *string](NewPassthru[*string]()))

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

func TestPointerDereferenceConvert(t *testing.T) {

	testCases := []struct {
		name        string
		value       any
		canConvert  bool
		expectValue any
		expectOk    bool
		expectError error
	}{
		{
			name:        "*string",
			value:       new("abcde"),
			canConvert:  true,
			expectValue: "abcde",
			expectOk:    true,
			expectError: nil,
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			converter := NewPointerDereference[any, string](NewWrapAnySource[*string, *string](NewPassthru[*string]()))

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
