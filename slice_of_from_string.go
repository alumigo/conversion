package conversion

import errors "github.com/alumigo/errors"

type SliceOfFromString[S ~[]Type, Type any] struct {
	SliceFromString[[]string, string]
	toValue Conversion[any, Type]

	//ComposeConvertTo[S]
	ComposeConvertToType[string, S]
}

func NewSliceOfFromStringDefault[Type any](
	separator string,
	value Conversion[any, Type],
) *SliceOfFromString[[]Type, Type] {

	return NewSliceOfFromString[[]Type, Type](separator, value)
}

func NewSliceOfFromString[S ~[]Type, Type any](
	separator string,
	value Conversion[any, Type],
) *SliceOfFromString[S, Type] {

	result := &SliceOfFromString[S, Type]{
		SliceFromString: *NewSliceFromString[[]string, string](separator),
		toValue:         value,
	}

	result.ComposeConvertToType.Conversion = result

	//result.ComposeConvertTo = ComposeConvertTo[S]{
	//	ComposeConversionPart: result,
	//}

	return result
}

//func (this *SliceOfFromString[S, Value]) Convert(value any) (any, bool, error) {
//
//	return this.ComposeConversionPart.ConvertTo(value)
//}

func (this *SliceOfFromString[S, Value]) Convert(value string) (result S, ok bool, err error) {

	var strings []string
	strings, ok, err = this.SliceFromString.Convert(value)
	if !ok || err != nil {
		return result, false, err
	}

	errs := make(errors.Map, len(strings))
	result = make(S, 0, len(strings))
	for i, val := range strings {

		var v Value
		v, ok, err = this.toValue.Convert(val)
		if err != nil {
			errs[i] = errors.NewKey(i, err)
			continue
		}
		if !ok {
			continue
		}
		result = append(result, v)
	}

	if len(errs) > 0 {
		return result, false, errs
	}

	return result, len(result) > 0, nil
}
