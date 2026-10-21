package conversion

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStringFromFloatCompatibility(t *testing.T) {

	var _ ConversionAny = NewStringFromFloatAll()
	var _ SourceAny = NewStringFromFloatAll()
	var _ TargetAny = NewStringFromFloatAll()
	var _ Source[any] = NewStringFromFloatAll()
	var _ Target[string] = NewStringFromFloatAll()
	var _ Conversion[any, string] = NewStringFromFloatAll()
}

func TestStringFromFloatIntegrity(t *testing.T) {

	result := NewStringFromFloatAll()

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
		assert.Equal(t, "", result.ZeroTarget())
		assert.Equal(t, "", result.ZeroTargetAny())
	}
}
