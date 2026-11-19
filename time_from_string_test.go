package conversion

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestTimeFromStringCompatibility(t *testing.T) {

	var _ ConversionAny = NewTimeFromStringDefault()
	var _ SourceAny = NewTimeFromStringDefault()
	var _ TargetAny = NewTimeFromStringDefault()
	var _ Source[string] = NewTimeFromStringDefault()
	var _ Target[time.Time] = NewTimeFromStringDefault()
	var _ Conversion[string, time.Time] = NewTimeFromStringDefault()
}

func TestTimeFromStringIntegrity(t *testing.T) {

	result := NewTimeFromStringDefault()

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
