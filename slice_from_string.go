package conversion

import (
	"strings"
)

type SliceFromString[ST ~[]T, T string] struct {
	separator string
	ComposeTargetType[ST]
	ComposeConvertToType[string, ST]
	ComposeAcceptType[string]
	ComposeIterableSelf[Conversion[string, ST]]
}

func NewSliceFromStringDefault(separator string) *SliceFromString[[]string, string] {

	return NewSliceFromString[[]string, string](separator)
}

func NewSliceFromString[S ~[]Type, Type string](separator string) *SliceFromString[S, Type] {

	result := &SliceFromString[S, Type]{
		separator: separator,
	}
	result.ComposeConvertToType.Conversion = result
	result.ComposeIterableSelf.Conversion = result

	return result
}

func (this *SliceFromString[ST, T]) Convert(value string) (ST, bool, error) {

	if len(value) == 0 {
		var s ST
		return s, true, nil
	}

	parts := strings.Split(value, this.separator)
	results := make(ST, len(parts))

	for i, part := range parts {
		results[i] = T(part)
	}

	return results, true, nil
}
