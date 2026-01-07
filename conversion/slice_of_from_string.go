package conversion

import (
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/errors/errorss"
)

type SliceOfFromString[Value any] struct {
	SliceFromString
	value Conversion[Value]
}

func NewSliceOfFromString[Value any](
	separator string,
	value Conversion[Value],
) *SliceOfFromString[Value] {

	return &SliceOfFromString[Value]{
		SliceFromString: *NewSliceFromString(separator),
		value:           value,
	}
}

func (this *SliceOfFromString[Value]) Convert(value any) (result []Value, ok bool, err error) {

	var strings []string
	strings, ok, err = this.SliceFromString.Convert(value)
	if !ok || err != nil {
		return result, false, err
	}

	errs := make(errorss.Errors, 0, len(strings))
	for i, val := range strings {

		var v Value
		v, ok, err = this.value.Convert(val)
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
