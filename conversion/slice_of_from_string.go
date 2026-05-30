package conversion

import (
	"github.com/aeralia/errors/errors"
)

type SliceOfFromString[S ~[]Type, Type any] struct {
	SliceFromString[[]string, string]
	toValue ConversionT[Type]

	ComposeConversion[S]
}

func NewSliceOfFromStringDefault[Type any](
	separator string,
	value ConversionT[Type],
) *SliceOfFromString[[]Type, Type] {

	return NewSliceOfFromString[[]Type, Type](separator, value)
}

func NewSliceOfFromString[S ~[]Type, Type any](
	separator string,
	value ConversionT[Type],
) *SliceOfFromString[S, Type] {

	result := &SliceOfFromString[S, Type]{
		SliceFromString: *NewSliceFromString[[]string, string](separator),
		toValue:         value,
	}

	result.ComposeConversion = ComposeConversion[S]{
		ComposeConversionPart: result,
	}

	return result
}

func (this *SliceOfFromString[S, Value]) Convert(value any) (any, bool, error) {

	return this.ComposeConversionPart.ConvertT(value)
}

func (this *SliceOfFromString[S, Value]) ConvertT(value any) (result S, ok bool, err error) {

	var strings []string
	strings, ok, err = this.SliceFromString.ConvertT(value)
	if !ok || err != nil {
		return result, false, err
	}

	errs := make(errors.Errors, 0, len(strings))
	result = make(S, 0, len(strings))
	for i, val := range strings {

		var v Value
		v, ok, err = this.toValue.ConvertT(val)
		if err != nil {
			errs = append(errs, errors.NewWithKey(i, err))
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
