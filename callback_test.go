package conversion

import (
	"slices"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCallbackCompatibility(t *testing.T) {

	callback := NewCallback[string, int](
		func(value any) bool {
			return true
		},
		func(value any) (int, bool) {

			v, ok := value.(int)
			return v, ok
		},
		func(value string, canConvert CallbackCanConvert) (int, bool, error) {

			if !canConvert(value) {
				return 0, false, nil
			}

			v, err := strconv.Atoi(value)
			return v, err == nil, err
		},
	)

	var _ ConversionAny = callback
	var _ SourceAny = callback
	var _ Source[string] = callback
	var _ TargetAny = callback
	var _ Target[int] = callback
	var _ Conversion[string, int] = callback
}

func TestCallbackIntegrity(t *testing.T) {

	result := NewCallback[string, int](
		func(value any) bool {
			return true
		},
		func(value any) (int, bool) {

			v, ok := value.(int)
			return v, ok
		},
		func(value string, canConvert CallbackCanConvert) (int, bool, error) {

			if !canConvert(value) {
				return 0, false, nil
			}

			v, err := strconv.Atoi(value)
			return v, err == nil, err
		},
	)

	{
		iterate := slices.Collect(result.IterateAny)
		assert.Equal(t, 1, len(iterate))
		assert.Equal(t, result, iterate[0])

	}
	{
		iterate := slices.Collect(result.Iterate)
		assert.Equal(t, 1, len(iterate))
		assert.Equal(t, result, iterate[0])
	}

	{
		assert.Equal(t, 0, result.ZeroTarget())
		assert.Equal(t, 0, result.ZeroTargetAny())
	}
}

func TestCallbackTarget(t *testing.T) {

	testCases := []struct {
		name           string
		value          any
		expectValue    any
		expectValueAny any
		expectOk       bool
	}{
		{
			name:           "int 1",
			value:          1,
			expectValue:    1,
			expectValueAny: 1,
			expectOk:       true,
		},
		{
			name:           "str 1",
			value:          "1",
			expectValue:    0,
			expectValueAny: 0,
			expectOk:       false,
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			result := NewCallback[string, int](
				func(value any) bool {
					return true
				},
				func(value any) (int, bool) {

					v, ok := value.(int)
					return v, ok
				},
				func(value string, canConvert CallbackCanConvert) (int, bool, error) {

					if !canConvert(value) {
						return 0, false, nil
					}

					v, err := strconv.Atoi(value)
					return v, err == nil, err
				},
			)

			{
				converted, ok := result.ToTarget(testCase.value)
				assert.Equal(t, testCase.expectOk, ok)
				assert.Equal(t, testCase.expectValue, converted)
			}

			{
				converted, ok := result.ToTargetAny(testCase.value)
				assert.Equal(t, testCase.expectOk, ok)
				assert.Equal(t, testCase.expectValueAny, converted)
			}

		})
	}

}

func TestCallback(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value any

		conversion ConversionAny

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
			conversion: NewCallback[any, int](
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
					expectValue: 0,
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

			result, ok, err := tc.conversion.ConvertAny(tc.value)
			assert.Equal(t, tc.expectValue, result)
			assert.Equal(t, tc.expectOk, ok)
			assert.Equal(t, tc.expectError, err)
			assert.Equal(t, tc.expectTarget, tc.conversion.ZeroTargetAny())

			for i, value := range tc.toTarget {
				r, ok1 := tc.conversion.ToTargetAny(value.param)
				assert.Equal(t, value.expectValue, r, i)
				assert.Equal(t, value.expectOk, ok1, i)
			}
		})
	}
}
