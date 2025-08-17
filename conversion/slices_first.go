package conversion

import (
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/wrapper/wrapper"
	"github.com/gookit/goutil/arrutil"
	"reflect"
)

type SlicesFirst[Value any] struct {
	convertibles *[]Convertible
	conversions  Conversions[Value]
}

func NewSlicesFirst[Value any](
	convertibles *[]Convertible,
) *SlicesFirst[Value] {

	return &SlicesFirst[Value]{
		convertibles: convertibles,
	}
}

func (n *SlicesFirst[Value]) ConvertAny(value any) (result any, ok bool, err error) {

	return n.Convert(value)
}

func (n *SlicesFirst[Value]) SetConversion(convertibles *[]Convertible) {

	n.convertibles = convertibles
	n.conversions = nil
}

func (n *SlicesFirst[Value]) Conversion() Conversions[Value] {

	if n.conversions != nil {
		return n.conversions
	}

	if n.convertibles == nil {
		return Conversions[Value]{}
	}

	n.conversions = arrutil.Map(*n.convertibles, func(input Convertible) (Conversion[Value], bool) {

		parser, valid := input.(Conversion[Value])

		if valid {

			self, ok := wrapper.Unwraps[*SlicesFirst[Value]](input)
			if ok && self == n {
				return n, false
			}
		}

		return parser, valid
	})

	return n.conversions
}

func (n *SlicesFirst[Value]) Converter(value any, build bool) (ok bool, convertible HelperCurryConditionReturn[Value]) {

	switch asserted := value.(type) {

	case Value:
		return true, HelperCurryCondition(build, asserted, n.ConvertValue)

	case []Value:
		return true, HelperCurryCondition(build, asserted, n.ConvertSliceValue)

	case []any:
		return true, HelperCurryCondition(build, asserted, n.ConvertSliceAny)

	case any:
		refValue := reflect.ValueOf(asserted)
		switch refValue.Kind() {
		case reflect.Array, reflect.Slice:
			return true, HelperCurryCondition(build, refValue, n.ConvertReflectValue)
		}

		if n.Conversion().IsConvertible(value) {
			return true, HelperCurryCondition(build, value, n.ConvertItemAny)
		}
	}

	return false, nil
}

func (n *SlicesFirst[Value]) Convertible(value any) (ok bool) {

	ok, _ = n.Converter(value, false)
	return ok
}

func (n *SlicesFirst[Value]) Convert(value any) (result Value, ok bool, err error) {

	convertible, fn := n.Converter(value, true)

	if convertible {

		return fn()
	}

	err = errors.NewType(reflect.TypeOf(result), reflect.TypeOf(value), nil)
	return

}

func (n *SlicesFirst[Value]) ConvertValue(value Value) (Value, bool, error) {

	return value, true, nil
}

func (n *SlicesFirst[Value]) ConvertSliceValue(values []Value) (result Value, ok bool, err error) {

	if len(values) > 0 {
		return values[0], true, nil
	}

	return
}

func (n *SlicesFirst[Value]) ConvertItemAny(values any) (result Value, ok bool, err error) {

	result, ok = values.(Value)
	if ok {
		return
	}

	return n.Conversion().Convert(values)

}

func (n *SlicesFirst[Value]) ConvertSliceAny(values []any) (result Value, ok bool, err error) {

	if len(values) > 0 {
		return n.ConvertItemAny(values[0])
	}

	return
}

func (n *SlicesFirst[Value]) ConvertReflectValue(refValue reflect.Value) (result Value, ok bool, err error) {

	if refValue.Len() > 0 {
		return n.ConvertItemAny(refValue.Index(0).Interface())
	}

	return result, false, nil

}
