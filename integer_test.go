package conversion

import (
	"slices"
	"testing"

	"github.com/alumigo/number"
	errors2 "github.com/alumigo/number"
	"github.com/stretchr/testify/assert"
)

func testGenerateAllIntType[Int number.Integer](v Int) []any {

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

func TestIntegerCompatibility(t *testing.T) {

	var _ ConversionAny = NewInteger[int]()
	var _ SourceAny = NewInteger[int]()
	var _ TargetAny = NewInteger[int]()
	var _ Source[any] = NewInteger[int]()
	var _ Target[int] = NewInteger[int]()
	var _ Conversion[any, int] = NewInteger[int]()
}

func TestIntegerIntegrity(t *testing.T) {

	result := NewInteger[int]()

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

func TestInteger(t *testing.T) {

	testCases := []struct {
		name            string
		values          []any
		conversion      ConversionAny
		expectCanCovert bool
		expectValue     any
		expectOk        bool
		expectError     error
	}{
		{
			name:            "to int from all types",
			conversion:      NewInteger[int](),
			values:          testGenerateAllIntType(42),
			expectValue:     42,
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to int8 from various types",
			conversion:      NewInteger[int8](),
			values:          testGenerateAllIntType(42),
			expectValue:     int8(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to int16 from various types",
			conversion:      NewInteger[int16](),
			values:          testGenerateAllIntType(42),
			expectValue:     int16(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to int32 from various types",
			conversion:      NewInteger[int32](),
			values:          testGenerateAllIntType(42),
			expectValue:     int32(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to int64 from various types",
			conversion:      NewInteger[int64](),
			values:          testGenerateAllIntType(42),
			expectValue:     int64(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to uint from various types",
			conversion:      NewInteger[uint](),
			values:          testGenerateAllIntType(42),
			expectValue:     uint(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to uint8 from various types",
			conversion:      NewInteger[uint8](),
			values:          testGenerateAllIntType(42),
			expectValue:     uint8(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to uint16 from various types",
			conversion:      NewInteger[uint16](),
			values:          testGenerateAllIntType(42),
			expectValue:     uint16(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to uint32 from various types",
			conversion:      NewInteger[uint32](),
			values:          testGenerateAllIntType(42),
			expectValue:     uint32(42),
			expectOk:        true,
			expectCanCovert: true,
			expectError:     nil,
		},
		{
			name:            "to uint16 from various types",
			conversion:      NewInteger[uint64](),
			values:          testGenerateAllIntType(42),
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
			expectError:     errors2.NewErrorOverflow(int8(0), 200),
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			for _, value := range testCase.values {

				ok := testCase.conversion.AcceptAny(value)
				assert.Equal(t, testCase.expectCanCovert, ok)

				result, ok, err := testCase.conversion.ConvertAny(value)
				assert.Equal(t, testCase.expectValue, result)
				assert.Equal(t, testCase.expectOk, ok)
				assert.Equal(t, testCase.expectError, err)
			}

		})
	}

}
