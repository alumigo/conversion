package conversion

import (
	"testing"

	"github.com/alumigo/container"
	"github.com/stretchr/testify/assert"
)

func TestContainerGet(t *testing.T) {

	t.Parallel()

	tests := []struct {
		name  string
		value any

		conversion Conversion

		expectCanConvert any
		expectValue      any
		expectTarget     any
		expectOk         bool
		expectError      error
	}{
		{
			name:       "success",
			conversion: NewContainerGet(NewBooleanFromNumber()),

			value:            container.NewPrimitive(1),
			expectCanConvert: true,
			expectValue:      true,
			expectOk:         true,
			expectTarget:     false,
			expectError:      nil,
		},
	}

	for _, tc := range tests {

		t.Run(tc.name, func(t *testing.T) {

			result, ok, err := tc.conversion.Convert(tc.value)
			assert.Equal(t, tc.expectValue, result)
			assert.Equal(t, tc.expectOk, ok)
			assert.Equal(t, tc.expectError, err)
			assert.Equal(t, tc.expectTarget, tc.conversion.Target())
			assert.Equal(t, tc.expectCanConvert, tc.conversion.CanConvert(tc.value))

		})
	}
}
