package conversion

import (
	"testing"

	"github.com/alumigo/container"
	"github.com/stretchr/testify/assert"
)

func TestContainerGetCompatibility(t *testing.T) {

	var _ ConversionAny = NewContainerGet[bool](&[]ConversionAny{NewBooleanFromNumber()})
	var _ SourceAny = NewContainerGet[bool](&[]ConversionAny{NewBooleanFromNumber()})
	var _ Source[container.GetAny] = NewContainerGet[bool](&[]ConversionAny{NewBooleanFromNumber()})
	var _ TargetAny = NewContainerGet[bool](&[]ConversionAny{NewBooleanFromNumber()})
	var _ Target[bool] = NewContainerGet[bool](&[]ConversionAny{NewBooleanFromNumber()})
	var _ Conversion[container.GetAny, bool] = NewContainerGet[bool](&[]ConversionAny{NewBooleanFromNumber()})
}

func TestContainerGet(t *testing.T) {

	t.Parallel()

	tests := []struct {
		name  string
		value any

		conversion ConversionAny

		expectCanConvert any
		expectValue      any
		expectTarget     any
		expectOk         bool
		expectError      error
	}{
		{
			name:       "success",
			conversion: NewContainerGet[bool](&[]ConversionAny{NewBooleanFromNumber()}),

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

			result, ok, err := tc.conversion.ConvertAny(tc.value)
			assert.Equal(t, tc.expectValue, result)
			assert.Equal(t, tc.expectOk, ok)
			assert.Equal(t, tc.expectError, err)
			assert.Equal(t, tc.expectTarget, tc.conversion.ZeroTargetAny())
			assert.Equal(t, tc.expectCanConvert, tc.conversion.AcceptAny(tc.value))

		})
	}
}
