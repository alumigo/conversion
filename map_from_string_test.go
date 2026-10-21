package conversion

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMapFromString(t *testing.T) {

	testCases := []struct {
		name            string
		value           any
		separator       string
		keyValue        string
		expectCanCovert bool
		expectValue     any
		expectOk        bool
		expectError     error
	}{
		{
			name:      "valid",
			value:     "data1:value1,data2:value2,data3:value3",
			separator: ",",
			keyValue:  ":",
			expectValue: map[string]string{
				"data1": "value1",
				"data2": "value2",
				"data3": "value3",
			},
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			conversion := NewMapFromString(testCase.separator, testCase.keyValue)

			ok := conversion.AcceptAny(testCase.value)
			assert.Equal(t, testCase.expectCanCovert, ok)

			result, ok, err := conversion.ConvertAny(testCase.value)
			assert.Equal(t, testCase.expectValue, result)
			assert.Equal(t, testCase.expectOk, ok)
			assert.Equal(t, testCase.expectError, err)

		})
	}

}
