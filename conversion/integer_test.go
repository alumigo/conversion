package conversion

import (
	"testing"

	errors2 "github.com/aeralia/number/errors"
	"github.com/aeralia/number/number"
	"github.com/stretchr/testify/assert"
)

func generateAllFromInt[Int number.Integer](v Int) []any {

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
		//lo.ToPtr(int(v)),
		//lo.ToPtr(int8(v)),
		//lo.ToPtr(int16(v)),
		//lo.ToPtr(int32(v)),
		//lo.ToPtr(int64(v)),
		//lo.ToPtr(uint(v)),
		//lo.ToPtr(uint8(v)),
		//lo.ToPtr(uint16(v)),
		//lo.ToPtr(uint32(v)),
		//lo.ToPtr(uint64(v)),
		//lo.ToPtr(float32(v)),
		//lo.ToPtr(float64(v)),
	}
}

func TestInteger(t *testing.T) {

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
			conversion:      NewInteger[int](),
			values:          generateAllFromInt(42),
			expectValue:     42,
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to int8 from various types",
			conversion:      NewInteger[int8](),
			values:          generateAllFromInt(42),
			expectValue:     int8(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to int16 from various types",
			conversion:      NewInteger[int16](),
			values:          generateAllFromInt(42),
			expectValue:     int16(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to int32 from various types",
			conversion:      NewInteger[int32](),
			values:          generateAllFromInt(42),
			expectValue:     int32(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to int64 from various types",
			conversion:      NewInteger[int64](),
			values:          generateAllFromInt(42),
			expectValue:     int64(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to uint from various types",
			conversion:      NewInteger[uint](),
			values:          generateAllFromInt(42),
			expectValue:     uint(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to uint8 from various types",
			conversion:      NewInteger[uint8](),
			values:          generateAllFromInt(42),
			expectValue:     uint8(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to uint16 from various types",
			conversion:      NewInteger[uint16](),
			values:          generateAllFromInt(42),
			expectValue:     uint16(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to uint32 from various types",
			conversion:      NewInteger[uint32](),
			values:          generateAllFromInt(42),
			expectValue:     uint32(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to uint16 from various types",
			conversion:      NewInteger[uint64](),
			values:          generateAllFromInt(42),
			expectValue:     uint64(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},

		{
			name:            "to int8o verflow",
			conversion:      NewInteger[int8](),
			values:          []any{200},
			expectValue:     int8(0),
			expectOk:        false,
			expectCanCovert: true,
			expectError:     errors2.NewOverflow(int8(0), 200),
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
