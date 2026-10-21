package conversion

import (
	"strings"
)

type SliceFromString[Slice ~[]String, String string] struct {
	separator string
	//ComposeConvertTo[S]
	ComposeTargetType[Slice]
	ComposeConvertToType[string, Slice]
}

func NewSliceFromStringDefault(separator string) *SliceFromString[[]string, string] {

	return NewSliceFromString[[]string, string](separator)
}

func NewSliceFromString[S ~[]Type, Type string](separator string) *SliceFromString[S, Type] {

	result := &SliceFromString[S, Type]{
		separator: separator,
	}
	result.ComposeConvertToType.Conversion = result
	//result.ComposeConvertTo = ComposeConvertTo[S]{
	//	ComposeConversionPart: result,
	//}
	return result
}

func (this *SliceFromString[Slice, String]) AcceptAny(value any) (ok bool) {
	_, ok = value.(string)
	return ok
}

//func (this *SliceFromString[Slice, String]) ConvertAny(value any) (any, bool, error) {
//
//	return this.Convert(value)
//}

func (this *SliceFromString[Slice, String]) Convert(value string) (Slice, bool, error) {

	if !this.AcceptAny(value) {
		return nil, false, nil
	}

	if len(value) == 0 {
		var s Slice
		return s, true, nil
	}

	parts := strings.Split(value, this.separator)
	results := make(Slice, len(parts))

	for i, part := range parts {
		results[i] = String(part)
	}

	return results, true, nil
}
