package conversion

import (
	"iter"
	"reflect"
)

type Slices[S ~[]Type, Type any] struct {
	ConversionT ConversionT[Type]
	ComposeConversion[S]
	Iterators func(value any) (bool, iter.Seq2[int, any])
}

func NewSlices[S ~[]Type, Type any](
	parses ConversionT[Type],
	iterators func(value any) (bool, iter.Seq2[int, any]),
) *Slices[S, Type] {

	if iterators == nil {
		iterators = func(value any) (bool, iter.Seq2[int, any]) {
			return false, nil
		}
	}

	result := &Slices[S, Type]{
		ConversionT: parses,
		Iterators:   iterators,
	}
	result.ComposeConversion.ComposeConversionPart = result

	return result
}

func (n *Slices[S, Type]) CanConvert(value any) (ok bool) {

	switch value.(type) {
	case S:
		return true
	case Type:
		return true

	case []Type:
		return true

	case []any:

		for _, v := range value.([]any) {

			if !n.ConversionT.CanConvert(v) {
				return false
			}
			return true
		}

		ok1, iterators := n.Iterators(value)

		if ok1 {

			for _, val := range iterators {
				if !n.ConversionT.CanConvert(val) {
					return false
				}
				return true
			}

			return true
		}

	default:
		reflect.ValueOf(value).Kind()
	}
	return false
}

func (n *Slices[S, Type]) ConvertT(value any) (result S, ok bool, err error) {

	switch asserted := value.(type) {
	case S:
		return asserted, true, nil
	case []Type:
		return asserted, true, nil
	case Type:
		return S{asserted}, true, nil
	case []any:
		for _, val := range asserted {
			var item Type
			item, ok, err = n.ConversionT.ConvertT(val)
			if !ok {
				return nil, false, err
			}
			result = append(result, item)
		}
		return result, true, err

	default:

		ok1, iterators := n.Iterators(value)

		if ok1 {

			for _, val := range iterators {
				var item Type
				item, ok, err = n.ConversionT.ConvertT(val)
				if !ok {
					return nil, false, err
				}
				result = append(result, item)
			}
			return result, true, err
		}
	}

	return

}
