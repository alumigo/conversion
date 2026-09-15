package conversion

import (
	"github.com/aeralia/number/number"
)

type Number[Value number.Number] struct {
	ComposeConversion[Value]
	conversion func(value any) (Value, error)
}

func NewNumber[Value number.Number]() *Number[Value] {

	result := &Number[Value]{}

	result.ComposeConversion = ComposeConversion[Value]{
		ComposeConversionPart: result,
	}
	result.conversion = number.ToNumberFactory[Value](false)

	return result
}

func (n *Number[Value]) CanConvert(value any) bool {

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

func (n *Number[Value]) ConvertT(value any) (_ Value, _ bool, _ error) {

	result, err := n.conversion(value)
	return result, err == nil, err

}
