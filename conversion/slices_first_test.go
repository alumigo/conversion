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
				&[]Conversion{
					NewNumberFromString[int](),
				},
			)

			converted, ok, err := reflection.ConvertT(testCase.value)
			assert.Equal(t, testCase.expectOk, ok)
			assert.Equal(t, testCase.expect, converted)
			assert.Equal(t, testCase.error, err)

		})
	}

}

func TestSlices(t *testing.T) {

	c := ConversionsT[string]{}
	c.AddConversions([]Conversion{NewStringFromNumber()})
	c.AddConversions([]Conversion{NewStringFromNumber()})
	c.AddConversions([]Conversion{NewStringFromNumber()})
	c.AddConversions([]Conversion{NewStringFromNumber()})
	c.AddConversions([]Conversion{NewStringFromNumber()})
	c.AddConversions([]Conversion{NewStringFromNumber()})
	c.AddConversions([]Conversion{NewStringFromNumber()})
	c.AddConversions([]Conversion{NewStringFromNumber()})
	c.AddConversions([]Conversion{NewStringFromNumber()})
	c.AddConversions([]Conversion{NewStringFromNumber()})

	assert.Equal(t, len(c), 10)
}
