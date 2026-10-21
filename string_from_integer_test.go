package conversion

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStringFromIntegerCompatibility(t *testing.T) {

	var _ ConversionAny = NewStringFromInteger()
	var _ SourceAny = NewStringFromInteger()
	var _ TargetAny = NewStringFromInteger()
	var _ Source[any] = NewStringFromInteger()
	var _ Target[string] = NewStringFromInteger()
	var _ Conversion[any, string] = NewStringFromInteger()
}

func TestStringFromIntegerIntegrity(t *testing.T) {

	result := NewStringFromInteger()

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
