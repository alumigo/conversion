package conversion

import (
	"github.com/aeralia/errors/errors"
	"strings"
)

type SplitString struct {
	separator string
}

func NewSplitString(separator string) *SplitString {
	return &SplitString{
		separator: separator,
	}
}

func (this *SplitString) Convertible(value any) (ok bool) {
	_, ok = value.(string)
	return ok
}

func (this *SplitString) ConvertAny(value any) (any, bool, error) {

	return this.Convert(value)
}

func (this *SplitString) Convert(value any) ([]string, bool, error) {

	if !this.Convertible(value) {
		return nil, false, errors.NewTypeFromValue("", value, nil)
	}

	return strings.Split(value.(string), this.separator), true, nil
}
