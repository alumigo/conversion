package conversion

import (
	"github.com/alumigo/number"
)

type Number[Value number.Number] struct {
	ComposeTargetType[Value]
	ComposeConvertToType[any, Value]
	conversion func(value any) (Value, error)
	ComposeIterableSelf[Conversion[any, Value]]
}

func NewNumber[Value number.Number]() *Number[Value] {

	result := &Number[Value]{}

	result.ComposeConvertToType.Conversion = result
	result.ComposeIterableSelf.Conversion = result

	result.conversion = number.ToNumberFactory[Value](false)

	return result
}

func (n *Number[Value]) AcceptAny(value any) bool {

	return n.Accept(value)
}

func (n *Number[Value]) Accept(value any) bool {

	switch value.(type) {
	case
		int,
		int8,
		int16,
		int32,
		int64,
		uint,
		uint8,
		uint16,
		uint32,
		uint64,
		float32,
		float64:
		return true
	default:
		return false

	}
}

func (n *Number[Value]) ConvertAny(value any) (any, bool, error) {

	return n.Convert(value)

}

func (n *Number[Value]) Convert(value any) (_ Value, _ bool, _ error) {

	if n.Accept(value) {

		result, err := n.conversion(value)
		return result, err == nil, err
	}

	return

}
