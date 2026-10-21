package conversion

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestTimeFromStringCompatibility(t *testing.T) {

	var _ ConversionAny = NewTimeFromString()
	var _ SourceAny = NewTimeFromString()
	var _ TargetAny = NewTimeFromString()
	var _ Source[string] = NewTimeFromString()
	var _ Target[time.Time] = NewTimeFromString()
	var _ Conversion[string, time.Time] = NewTimeFromString()
}

func TestTimeFromStringIntegrity(t *testing.T) {

	result := NewTimeFromString()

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
		assert.Equal(t, time.Time{}, result.ZeroTarget())
		assert.Equal(t, time.Time{}, result.ZeroTargetAny())
	}
}
