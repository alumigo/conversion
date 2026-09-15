package conversion

import (
	"testing"

	errors2 "github.com/aeralia/number/errors"
	"github.com/aeralia/number/number"
	"github.com/stretchr/testify/assert"
)

func generateAllFromNumber[Int number.Number](v Int) []any {

	return []any{
		int(v),
		int8(v),
		int16(v),
		int32(v),
		int64(v),
		uint(v),
		uint8(v),
		uint16(v),
		uint32(v),
		uint64(v),
		float32(v),
		float64(v),
	}
}

func TestNumber(t *testing.T) {

	testCases := []struct {
		name            string
		values          []any
		conversion      Conversion
		expectCanCovert bool
		expectValue     any
		expectOk        bool
		expectError     error
	}{
		{
			name:            "to int from all types",
			conversion:      NewNumber[int](),
			values:          generateAllFromNumber(42),
			expectValue:     42,
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to int8 from various types",
			conversion:      NewNumber[int8](),
			values:          generateAllFromNumber(42),
			expectValue:     int8(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to int16 from various types",
			conversion:      NewNumber[int16](),
			values:          generateAllFromNumber(42),
			expectValue:     int16(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to int32 from various types",
			conversion:      NewNumber[int32](),
			values:          generateAllFromNumber(42),
			expectValue:     int32(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to int64 from various types",
			conversion:      NewNumber[int64](),
			values:          generateAllFromNumber(42),
			expectValue:     int64(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to uint from various types",
			conversion:      NewNumber[uint](),
			values:          generateAllFromNumber(42),
			expectValue:     uint(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to uint8 from various types",
			conversion:      NewNumber[uint8](),
			values:          generateAllFromNumber(42),
			expectValue:     uint8(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to uint16 from various types",
			conversion:      NewNumber[uint16](),
			values:          generateAllFromNumber(42),
			expectValue:     uint16(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to uint32 from various types",
			conversion:      NewNumber[uint32](),
			values:          generateAllFromNumber(42),
			expectValue:     uint32(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to uint64 from various types",
			conversion:      NewNumber[uint64](),
			values:          generateAllFromNumber(42),
			expectValue:     uint64(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to float32 from various types",
			conversion:      NewNumber[float32](),
			values:          generateAllFromNumber(42),
			expectValue:     float32(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to float64 from various types",
			conversion:      NewNumber[float64](),
			values:          generateAllFromNumber(42),
			expectValue:     float64(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},

		{
			name:            "to int8 overflow",
			conversion:      NewNumber[int8](),
			values:          []any{200},
			expectValue:     int8(0),
			expectOk:        false,
			expectCanCovert: true,
			expectError:     errors2.NewErrorOverflow(int8(0), 200),
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			for _, value := range testCase.values {

				ok := testCase.conversion.CanConvert(value)
				assert.Equal(t, testCase.expectCanCovert, ok)

				result, ok, err := testCase.conversion.Convert(value)
				assert.Equal(t, testCase.expectValue, result)
				assert.Equal(t, testCase.expectOk, ok)
				assert.Equal(t, testCase.expectError, err)
			}

		})
	}

}
