package conversion

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSliceFromStringCompatibility(t *testing.T) {

	var _ ConversionAny = NewSliceFromString[[]string](",")
	var _ SourceAny = NewSliceFromString[[]string](",")
	var _ TargetAny = NewSliceFromString[[]string](",")
	var _ Source[string] = NewSliceFromString[[]string](",")
	var _ Target[[]string] = NewSliceFromString[[]string](",")
	var _ Conversion[string, []string] = NewSliceFromString[[]string](",")
}

func TestSliceFromString(t *testing.T) {

	testCases := []struct {
		name            string
		value           string
		separator       string
		expectCanCovert bool
		expectValue     any
		expectOk        bool
		expectError     error
	}{
		{
			name:      "valid",
			value:     "data1:value1,data2:value2,data3:value3",
			separator: ",",
			expectValue: []string{
				"data1:value1",
				"data2:value2",
				"data3:value3",
			},
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			conversion := NewSliceFromStringDefault(testCase.separator)

			ok := conversion.AcceptAny(testCase.value)
			assert.Equal(t, testCase.expectCanCovert, ok)

			result, ok, err := conversion.Convert(testCase.value)
			assert.Equal(t, testCase.expectValue, result)
			assert.Equal(t, testCase.expectOk, ok)
			assert.Equal(t, testCase.expectError, err)

		})
	}

}
