package conversion

import (
	"reflect"

	"github.com/aeralia/errors/errors"
	"github.com/aeralia/number/number"
)

type Integer[Value number.Integer] struct {
	ComposeConversion[Value]
}

func NewInteger[Value number.Integer]() *Integer[Value] {

	result := &Integer[Value]{}

	result.ComposeConversion = ComposeConversion[Value]{
		ComposeConversionPart: result,
	}
	return result

}

func (n *Integer[Value]) Convert(value any) (result any, ok bool, err error) {

	return n.ConvertT(value)
}

func (n *Integer[Value]) CanConvert(value any) bool {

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

func (n *Integer[Value]) ConvertT(value any) (_ Value, _ bool, _ error) {

	switch asserted := value.(type) {
	case Value:
		return asserted, true, nil
	case int:
		return Value(asserted), true, nil
	case int8:
		return Value(asserted), true, nil
	case int16:
		return Value(asserted), true, nil
	case int32:
		return Value(asserted), true, nil
	case int64:
		return Value(asserted), true, nil
	case uint:
		return Value(asserted), true, nil
	case uint8:
		return Value(asserted), true, nil
	case uint16:
		return Value(asserted), true, nil
	case uint32:
		return Value(asserted), true, nil
	case uint64:
		return Value(asserted), true, nil
	case float32:
		return Value(asserted), true, nil
	case float64:
		return Value(asserted), true, nil

	case *Value:
		if asserted == nil {
			return
		}
		return *asserted, true, nil

	case *int:
		if asserted == nil {
			return
		}
		return Value(*asserted), true, nil

	case *int8:
		if asserted == nil {
			return
		}
		return Value(*asserted), true, nil

	case *int16:
		if asserted == nil {
			return
		}
		return Value(*asserted), true, nil

	case *int32:
		if asserted == nil {
			return
		}
		return Value(*asserted), true, nil

	case *int64:
		if asserted == nil {
			return
		}
		return Value(*asserted), true, nil

	case *uint:
		if asserted == nil {
			return
		}
		return Value(*asserted), true, nil

	case *uint8:
		if asserted == nil {
			return
		}
		return Value(*asserted), true, nil

	case *uint16:
		if asserted == nil {
			return
		}
		return Value(*asserted), true, nil

	case *uint32:
		if asserted == nil {
			return
		}
		return Value(*asserted), true, nil

	case *uint64:
		if asserted == nil {
			return
		}
		return Value(*asserted), true, nil

	case *float32:
		if asserted == nil {
			return
		}
		return Value(*asserted), true, nil

	case *float64:
		if asserted == nil {
			return
		}
		return Value(*asserted), true, nil
	}

	var result Value
	return result, false, errors.NewType(reflect.TypeOf(result), reflect.TypeOf(value), nil)
}
