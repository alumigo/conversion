package conversion

import (
	"encoding"
	"encoding/json"
	"testing"
	"time"

	"github.com/alumigo/function"
	"github.com/stretchr/testify/assert"
)

func TestFiltersFromAny(t *testing.T) {

	t.Parallel()

	tests := []struct {
		name string

		conversion    func([]ConversionAny) []ConversionAny
		argConversion []ConversionAny
		expectValue   func([]ConversionAny) []ConversionAny
	}{
		{
			name: "success",
			conversion: func(values []ConversionAny) []ConversionAny {
				return Conversions[any, encoding.TextUnmarshaler](FiltersFromAny[any, encoding.TextUnmarshaler](values, nil)).ToAnys()
			},

			argConversion: []ConversionAny{
				NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),
				NewPointerDereference[any, time.Time](NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal)),
			},
			expectValue: func(values []ConversionAny) []ConversionAny {
				result, ok := NewWrapAssertTarget[any, encoding.TextUnmarshaler](values[0])
				assert.True(t, ok)
				return []ConversionAny{result}
			},
		},
	}

	for _, tc := range tests {

		t.Run(tc.name, func(t *testing.T) {

			result := tc.conversion(tc.argConversion)
			expected := tc.expectValue(tc.argConversion)

			assert.EqualValues(t, len(expected), len(result))

			for i, value := range expected {
				assert.EqualValues(t, value, result[i])
			}

		})
	}
}
