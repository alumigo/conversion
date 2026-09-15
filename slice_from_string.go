package conversion

import (
	"strings"
)

type SliceFromString[S ~[]Type, Type string] struct {
	separator string
	ComposeConversion[S]
}

func NewSliceFromStringDefault(separator string) *SliceFromString[[]string, string] {

	return NewSliceFromString[[]string, string](separator)
}

func NewSliceFromString[S ~[]Type, Type string](separator string) *SliceFromString[S, Type] {

	result := &SliceFromString[S, Type]{
		separator: separator,
	}
	result.ComposeConversion = ComposeConversion[S]{
		ComposeConversionPart: result,
	}
	return result
}

func (this *SliceFromString[S, Type]) CanConvert(value any) (ok bool) {
	_, ok = value.(string)
	return ok
}

func (this *SliceFromString[S, Type]) Convert(value any) (any, bool, error) {

	return this.ConvertT(value)
}

func (this *SliceFromString[S, Type]) ConvertT(value any) (S, bool, error) {

	if !this.CanConvert(value) {
		return nil, false, nil
	}

	str := value.(string)
	if len(str) == 0 {
		return nil, false, nil
	}

	parts := strings.Split(str, this.separator)
	results := make(S, len(parts))

	for i, part := range parts {
		results[i] = Type(part)
	}

	return results, true, nil
}
