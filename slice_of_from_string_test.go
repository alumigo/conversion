package conversion

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSliceOfFromString(t *testing.T) {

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
			name:            "valid",
			value:           "10,20,30",
			separator:       ",",
			expectValue:     []int{10, 20, 30},
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			conversion := NewSliceOfFromStringDefault[int](testCase.separator, NewNumberFromString[int]())

			ok := conversion.AcceptAny(testCase.value)
			assert.Equal(t, testCase.expectCanCovert, ok)

			result, ok, err := conversion.Convert(testCase.value)
			assert.Equal(t, testCase.expectValue, result)
			assert.Equal(t, testCase.expectOk, ok)
			assert.Equal(t, testCase.expectError, err)

		})
	}

}
