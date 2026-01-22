package conversion

import (
	"strings"
)

type SliceFromString struct {
	separator string
	ComposeConversion[[]string]
}

func NewSliceFromString(separator string) *SliceFromString {

	result := &SliceFromString{
		separator: separator,
	}
	result.ComposeConversion = ComposeConversion[[]string]{
		ComposeConversionPart: result,
	}
	return result
}

func (this *SliceFromString) CanConvert(value any) (ok bool) {
	_, ok = value.(string)
	return ok
}

func (this *SliceFromString) Convert(value any) (any, bool, error) {

	return this.ConvertT(value)
}

func (this *SliceFromString) ConvertT(value any) ([]string, bool, error) {

	if !this.CanConvert(value) {
		return nil, false, nil
	}

	str := value.(string)
	if len(str) == 0 {
		return nil, false, nil
	}

	return strings.Split(str, this.separator), true, nil
}
