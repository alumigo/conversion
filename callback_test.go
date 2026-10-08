package conversion

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCallback(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value any

		conversion Conversion

		toTarget []struct {
			param       any
			expectValue any
			expectOk    bool
		}

		expectCanConvert any
		expectValue      any
		expectTarget     any
		expectOk         bool
		expectError      error
	}{
		{
			name: "success",
			conversion: NewCallback[int](
				func(value any) bool {
					_, ok := value.(string)
					return ok
				},
				func(value any) (int, bool) {

					v, ok := value.(int)
					return v, ok
				},
				func(value any, canConvert CallbackCanConvert) (int, bool, error) {

					if !canConvert(value) {
						return 0, false, nil
					}

					v, err := strconv.Atoi(value.(string))
					return v, err == nil, err
				},
			),

			toTarget: []struct {
				param       any
				expectValue any
				expectOk    bool
			}{
				{
					param:       "1",
					expectValue: nil,
					expectOk:    false,
				},
				{
					param:       1,
					expectValue: 1,
					expectOk:    true,
				},
			},

			value:            "1",
			expectCanConvert: true,
			expectValue:      1,
			expectOk:         true,
			expectTarget:     0,
			expectError:      nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {

			result, ok, err := tc.conversion.Convert(tc.value)
			assert.Equal(t, tc.expectValue, result)
			assert.Equal(t, tc.expectOk, ok)
			assert.Equal(t, tc.expectError, err)
			assert.Equal(t, tc.expectTarget, tc.conversion.Result())

			for _, value := range tc.toTarget {
				r, ok1 := tc.conversion.ToResult(value.param)
				assert.Equal(t, value.expectValue, r)
				assert.Equal(t, value.expectOk, ok1)
			}
		})
	}
}
