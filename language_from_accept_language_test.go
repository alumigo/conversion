package conversion

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/text/language"
)

func TestLanguageFromAcceptLanguageCompatibility(t *testing.T) {

	var _ ConversionAny = NewLanguageFromAcceptLanguage()
	var _ SourceAny = NewLanguageFromAcceptLanguage()
	var _ TargetAny = NewLanguageFromAcceptLanguage()
	var _ Source[string] = NewLanguageFromAcceptLanguage()
	var _ Target[[]language.Tag] = NewLanguageFromAcceptLanguage()
	var _ Conversion[string, []language.Tag] = NewLanguageFromAcceptLanguage()
}

func TestLanguageFromAcceptLanguageIntegrity(t *testing.T) {

	result := NewLanguageFromAcceptLanguage()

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
		var tm []language.Tag
		assert.Equal(t, tm, result.ZeroTarget())
		assert.Equal(t, tm, result.ZeroTargetAny())
	}
}

func TestLanguageFromAcceptLanguage(t *testing.T) {

	t.Parallel()

	tests := []struct {
		name  string
		value string

		conversion Conversion[string, []language.Tag]

		expectCanConvert any
		expectValue      []language.Tag
		expectTarget     []language.Tag
		expectOk         bool
		expectError      error
	}{
		{
			name:       "success",
			conversion: NewLanguageFromAcceptLanguage(),

			value:            "fr-CH, fr;q=0.9, en;q=0.8, de;q=0.7",
			expectCanConvert: true,
			expectValue: []language.Tag{
				language.MustParse("fr-CH"),
				language.French,
				language.English,
				language.German,
			},
			expectOk:     true,
			expectTarget: []language.Tag(nil),
			expectError:  nil,
		},
	}

	for _, tc := range tests {

		t.Run(tc.name, func(t *testing.T) {

			assert.Equal(t, tc.expectTarget, tc.conversion.ZeroTarget())
			assert.Equal(t, tc.expectCanConvert, tc.conversion.Accept(tc.value))

			result, ok, err := tc.conversion.Convert(tc.value)
			assert.Equal(t, tc.expectValue, result)
			assert.Equal(t, tc.expectOk, ok)
			assert.Equal(t, tc.expectError, err)

		})
	}
}
