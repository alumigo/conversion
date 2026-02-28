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
	result.conversion = number.NumberFactory[Value](false)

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

//func (n *Number[Value]) Convert(value any) (any, bool, error) {
//
//	return n.ConvertT(value)
//}

func (n *Number[Value]) ConvertT(value any) (_ Value, _ bool, _ error) {

	result, err := n.conversion(value)
	return result, err == nil, err
	//
	//switch asserted := value.(type) {
	//case Value:
	//	return asserted, true, nil
	//case float32:
	//	return Value(asserted), true, nil
	//case float64:
	//	return Value(asserted), true, nil
	//case int:
	//	return Value(asserted), true, nil
	//case int8:
	//	return Value(asserted), true, nil
	//case int16:
	//	return Value(asserted), true, nil
	//case int32:
	//	return Value(asserted), true, nil
	//case int64:
	//	return Value(asserted), true, nil
	//case uint:
	//	return Value(asserted), true, nil
	//case uint8:
	//	return Value(asserted), true, nil
	//case uint16:
	//	return Value(asserted), true, nil
	//case uint32:
	//	return Value(asserted), true, nil
	//case uint64:
	//	return Value(asserted), true, nil
	//
	//case *Value:
	//	if asserted == nil {
	//		return
	//	}
	//	return *asserted, true, nil
	//case *float32:
	//	if asserted == nil {
	//		return
	//	}
	//	return Value(*asserted), true, nil
	//case *float64:
	//	if asserted == nil {
	//		return
	//	}
	//	return Value(*asserted), true, nil
	//case *int:
	//	if asserted == nil {
	//		return
	//	}
	//	return Value(*asserted), true, nil
	//case *int8:
	//	if asserted == nil {
	//		return
	//	}
	//	return Value(*asserted), true, nil
	//case *int16:
	//	if asserted == nil {
	//		return
	//	}
	//	return Value(*asserted), true, nil
	//case *int32:
	//	if asserted == nil {
	//		return
	//	}
	//	return Value(*asserted), true, nil
	//case *int64:
	//	if asserted == nil {
	//		return
	//	}
	//	return Value(*asserted), true, nil
	//case *uint:
	//	if asserted == nil {
	//		return
	//	}
	//	return Value(*asserted), true, nil
	//case *uint8:
	//	if asserted == nil {
	//		return
	//	}
	//	return Value(*asserted), true, nil
	//case *uint16:
	//	if asserted == nil {
	//		return
	//	}
	//	return Value(*asserted), true, nil
	//case *uint32:
	//	if asserted == nil {
	//		return
	//	}
	//	return Value(*asserted), true, nil
	//case *uint64:
	//	if asserted == nil {
	//		return
	//	}
	//	return Value(*asserted), true, nil
	//}
	//
	//return
}
