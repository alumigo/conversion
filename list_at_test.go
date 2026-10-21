package conversion

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSlicesFirst(t *testing.T) {

	testCases := []struct {
		name     string
		value    any
		expect   any
		expectOk bool
		error    any
	}{
		{
			name:     "int",
			value:    5,
			expect:   0,
			expectOk: false,
		},
		{
			name:     "string",
			value:    "5",
			expect:   0,
			expectOk: false,
		},
		{
			name:     "slice int",
			value:    []int{5},
			expect:   5,
			expectOk: true,
		},
		{
			name:     "slice string",
			value:    []string{"5"},
			expect:   0,
			expectOk: false,
		},
		{
			name:     "slice any(int)",
			value:    []any{5},
			expect:   5,
			expectOk: true,
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			reflection := NewListAtDefault[int](0) //&[]Any{
			//	NewNumberFromString[int](),
			//},

			converted, ok, err := reflection.Convert(testCase.value)
			assert.Equal(t, testCase.expectOk, ok)
			assert.Equal(t, testCase.expect, converted)
			assert.Equal(t, testCase.error, err)

		})
	}

}
