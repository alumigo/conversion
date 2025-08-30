package conversion

import (
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/number/number"
	"reflect"
)

type Number[Value number.Number] struct {
}

func NewNumber[Value number.Number]() *Number[Value] {
	return &Number[Value]{}
}

func (n *Number[Value]) Convertible(value any) bool {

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

func (n *Number[Value]) Convert(value any) (Value, bool, error) {

	result, ok := value.(Value)
	if ok {
		return result, true, nil
	}

	switch asserted := value.(type) {
	case float32:
		return Value(asserted), true, nil
	case float64:
		return Value(asserted), true, nil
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
	}

	return result, false, errors.NewType(reflect.TypeOf(result), reflect.TypeOf(value), nil)
}
