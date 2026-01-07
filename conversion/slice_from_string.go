package conversion

import (
	"strings"
)

type SliceFromString struct {
	separator string
}

func NewSliceFromString(separator string) *SliceFromString {
	return &SliceFromString{
		separator: separator,
	}
}

func (this *SliceFromString) Convertible(value any) (ok bool) {
	_, ok = value.(string)
	return ok
}

func (this *SliceFromString) ConvertAny(value any) (any, bool, error) {

	return this.Convert(value)
}

func (this *SliceFromString) Convert(value any) ([]string, bool, error) {

	if !this.Convertible(value) {
		return nil, false, nil
	}

	str := value.(string)
	if len(str) == 0 {
		return nil, false, nil
	}

	return strings.Split(str, this.separator), true, nil
}
