package conversion

import (
	"github.com/stretchr/testify/assert"
	"testing"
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
			expect:   5,
			expectOk: true,
		},
		{
			name:     "string",
			value:    "5",
			expect:   5,
			expectOk: true,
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
			expect:   5,
			expectOk: true,
		},
		{
			name:     "slice any(string)",
			value:    []any{"5"},
			expect:   5,
			expectOk: true,
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			reflection := NewSlicesFirst[int](
				&[]Convertible{
					NewNumberFromString[int](),
				},
			)

			converted, ok, err := reflection.Convert(testCase.value)
			assert.Equal(t, testCase.expectOk, ok)
			assert.Equal(t, testCase.expect, converted)
			assert.Equal(t, testCase.error, err)

		})
	}

}
