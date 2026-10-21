package conversion

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/alumigo/function"
	"github.com/stretchr/testify/assert"
)

func TestJsonUnmarshaler(t *testing.T) {

	t.Parallel()

	tests := []struct {
		name  string
		value any

		conversion Conversion[any, *time.Time]

		expectCanConvert any
		expectValue      any
		expectTarget     any
		expectOk         bool
		expectError      error
	}{
		{
			name:       "success",
			conversion: NewJsonUnmarshaler[*time.Time](function.New[time.Time], json.Marshal),

			value:            "2026-01-02T15:04:05-08:00",
			expectCanConvert: true,
			expectValue: func() *time.Time {
				expectValue, err := time.Parse("2006-01-02T15:04:05Z07:00", "2026-01-02T15:04:05-08:00")
				assert.NoError(t, err)
				return &expectValue
			}(),
			expectOk:     true,
			expectTarget: func() *time.Time { return nil }(),
			expectError:  nil,
		},
	}

	for _, tc := range tests {

		t.Run(tc.name, func(t *testing.T) {

			assert.Equal(t, tc.expectTarget, tc.conversion.ZeroTarget())
			assert.Equal(t, tc.expectCanConvert, tc.conversion.Accept(tc.value))

			result, ok, err := tc.conversion.Convert(tc.value)
			assert.Equal(t, tc.expectValue, result)
			assert.Equal(t, tc.expectOk, ok)
			assert.Equal(t, tc.expectError, err)

		})
	}
}
