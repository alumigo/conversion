package conversion

import errors "github.com/alumigo/errors"

type SliceOfFromString[S ~[]Type, Type any] struct {
	SliceFromString[[]string, string]
	toValue ConversionAny

	ComposeConvertToType[string, S]

	ComposeTargetType[S]
	ComposeAcceptType[string]
	ComposeIterableSelf[Conversion[string, S]]
}

func NewSliceOfFromStringDefault[Type any](
	separator string,
	value ConversionAny,
) *SliceOfFromString[[]Type, Type] {

	return NewSliceOfFromString[[]Type, Type](separator, value)
}

func NewSliceOfFromString[S ~[]Type, Type any](
	separator string,
	value ConversionAny,
) *SliceOfFromString[S, Type] {

	result := &SliceOfFromString[S, Type]{
		SliceFromString: *NewSliceFromString[[]string, string](separator),
		toValue:         value,
	}

	result.ComposeConvertToType.Conversion = result

	return result
}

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
		//converted, ok, err := ConvertAnyToTarget[T](this.Conversion, item)
		//v, ok, err = this.toValue.Convert(val)
		v, ok, err = ConvertAnyToTarget[Value](this.toValue, val)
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
