package conversion

import (
	"iter"

	"github.com/aeralia/errors/errors"
)

type Slices[S ~[]Type, Type any] struct {
	ConversionT ConversionT[Type]
	ComposeConversion[S]
	Iterators func(value any) (bool, int, iter.Seq2[int, any])
}

func NewSlices[S ~[]Type, Type any](
	parses ConversionT[Type],
	iterators func(value any) (bool, int, iter.Seq2[int, any]),
) *Slices[S, Type] {

	if iterators == nil {
		iterators = func(value any) (bool, int, iter.Seq2[int, any]) {
			return false, 0, nil
		}
	}

	result := &Slices[S, Type]{
		ConversionT: parses,
		Iterators:   iterators,
	}
	result.ComposeConversion.ComposeConversionPart = result

	return result
}

func (n *Slices[S, Type]) CanConvert(value any) bool {

	switch value.(type) {
	case S:
		return true
	case Type:
		return true

	case []Type:
		return true
	}

	ok, _, iterators := n.Iterators(value)

	if !ok {
		return false
	}

	for _, val := range iterators {

		if !n.ConversionT.CanConvert(val) {
			return false
		}
	}

	return true

}

func (n *Slices[S, Type]) ConvertT(value any) (S, bool, error) {

	switch asserted := value.(type) {
	case S:
		return asserted, true, nil
	case []Type:
		return S(asserted), true, nil
	case Type:
		return S{asserted}, true, nil
	}

	ok1, length, iterators := n.Iterators(value)

	if !ok1 {
		return nil, false, nil
	}

	result := make(S, 0, length)

	for i, val := range iterators {

		item, ok, err := n.ConversionT.ConvertT(val)
		if !ok {

			if err != nil {
				err = errors.Map{
					i: err,
				}
			}

			return nil, false, err
		}

		result = append(result, item)
	}
	return result, true, nil

}
