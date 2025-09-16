package conversion

import (
	"reflect"

	"github.com/aeralia/errors/errors"
	"github.com/aeralia/number/number"
)

type Integer[Value number.Integer] struct {
}

func NewInteger[Value number.Integer]() *Integer[Value] {
	return &Integer[Value]{}

}

func (n *Integer[Value]) ConvertAny(value any) (result any, ok bool, err error) {

	return n.Convert(value)
}

func (n *Integer[Value]) Convertible(value any) bool {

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

func (n *Integer[Value]) Convert(value any) (_ Value, _ bool, _ error) {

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
