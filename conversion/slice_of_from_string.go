package conversion

import (
	"github.com/aeralia/errors/errors"
)

type SliceOfFromString[Value any] struct {
	SliceFromString
	value ConversionT[Value]

	ComposeConversion[[]Value]
}

func NewSliceOfFromString[Value any](
	separator string,
	value ConversionT[Value],
) *SliceOfFromString[Value] {

	result := &SliceOfFromString[Value]{
		SliceFromString: *NewSliceFromString(separator),
		value:           value,
	}

	result.ComposeConversion = ComposeConversion[[]Value]{
		ComposeConversionPart: result,
	}

	return result
}

func (this *SliceOfFromString[Value]) ConvertT(value any) (result []Value, ok bool, err error) {

	var strings []string
	strings, ok, err = this.SliceFromString.ConvertT(value)
	if !ok || err != nil {
		return result, false, err
	}

	errs := make(errors.Errors, 0, len(strings))
	for i, val := range strings {

		var v Value
		v, ok, err = this.value.ConvertT(val)
		if err != nil {
			errs = append(errs, errors.NewWithKey([]any{i}, err))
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
