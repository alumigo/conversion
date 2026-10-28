package conversion

import (
	"golang.org/x/text/language"
)

type LanguageFromAcceptLanguage struct {
	ComposeTargetType[[]language.Tag]
	ComposeConvertToType[string, []language.Tag]
	ComposeAcceptType[string]
	ComposeIterableSelf[Conversion[string, []language.Tag]]
}

func NewLanguageFromAcceptLanguage() *LanguageFromAcceptLanguage {

	result := &LanguageFromAcceptLanguage{}
	result.ComposeConvertToType.Conversion = result
	result.ComposeIterableSelf.Conversion = result

	return result
}

func (this *LanguageFromAcceptLanguage) Convert(value string) ([]language.Tag, bool, error) {

	if len(value) == 0 {
		return nil, false, nil
	}

	tag, _, err := language.ParseAcceptLanguage(value)
	return tag, err == nil && len(tag) > 0, err

}
