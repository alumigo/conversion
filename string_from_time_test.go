package conversion

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestStringFromTimeCompatibility(t *testing.T) {

	var _ ConversionAny = NewStringFromTimeRFC3339()
	var _ SourceAny = NewStringFromTimeRFC3339()
	var _ TargetAny = NewStringFromTimeRFC3339()
	var _ Source[time.Time] = NewStringFromTimeRFC3339()
	var _ Target[string] = NewStringFromTimeRFC3339()
	var _ Conversion[time.Time, string] = NewStringFromTimeRFC3339()
}

func TestStringFromTimeIntegrity(t *testing.T) {

	result := NewStringFromTimeRFC3339()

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
