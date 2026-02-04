package conversion

import (
	"reflect"
)

type slicesFirstMode int

const (
	slicesFirstModeInvalid slicesFirstMode = iota
	slicesFirstModeType
	slicesFirstModeSliceType
	slicesFirstModeSliceAny
	slicesFirstModeAnyList
	slicesFirstModeAnyConvertible
)

type SlicesFirst[Value any] struct {
	//convertibles []Conversion
	conversions *[]Conversion
	ComposeConversion[Value]
}

func NewSlicesFirst[Value any](
	conversions *[]Conversion,
) *SlicesFirst[Value] {

	result := &SlicesFirst[Value]{
		conversions: conversions,
	}
	result.ComposeConversion = ComposeConversion[Value]{
		ComposeConversionPart: result,
	}

	return result
}

func (n *SlicesFirst[Value]) Convert(value any) (result any, ok bool, err error) {

	return n.ConvertT(value)
}

func (n *SlicesFirst[Value]) SetConversion(conversions *[]Conversion) {

	n.conversions = conversions
}

func (n *SlicesFirst[Value]) GetConversion() *[]Conversion {

	return n.conversions
}

//func (n *SlicesFirst[Value]) Conversion() ConversionsT[Value] {
//
//	if n.conversions != nil {
//		return n.conversions
//	}
//
//	if n.convertibles == nil {
//		return ConversionsT[Value]{}
//	}
//
//	n.conversions = arrutil.Map(*n.convertibles, func(input Conversion) (ConversionT[Value], bool) {
//
//		parser, valid := input.(ConversionT[Value])
//
//		if valid {
//
//			self, ok := wrapper.Unwraps[*SlicesFirst[Value]](input)
//			if ok && self == n {
//				return n, false
//			}
//		}
//
//		return parser, valid
//	})
//
//	return n.conversions
//}

func (n *SlicesFirst[Value]) CanConvert(value any) (ok bool) {

	_, ok = n.convertMode(value)
	return ok
}

func (n *SlicesFirst[Value]) ConvertableSub(value any) (ok bool) {

	var self *SlicesFirst[Value]
	var assert ConversionT[Value]

	for _, sub := range *n.conversions {

		self, ok = sub.(*SlicesFirst[Value])
		if ok && self == n {
			continue
		}

		assert, ok = sub.(ConversionT[Value])
		if !ok {
			continue
		}

		if assert.CanConvert(value) {
			return true
		}

	}

	return false
}

func (n *SlicesFirst[Value]) ConvertSub(value any) (result Value, ok bool, err error) {

	var self *SlicesFirst[Value]
	var assert ConversionT[Value]

	for _, sub := range *n.conversions {

		self, ok = sub.(*SlicesFirst[Value])
		if ok && self == n {
			continue
		}
		assert, ok = sub.(ConversionT[Value])
		if !ok {
			continue
		}

		result, ok, err = assert.ConvertT(value)
		if ok || err != nil {
			return
		}
	}
	//slices.Equal()
	//var self *SlicesFirst[Value]
	//var conv ConversionT[Value]
	//for _ := range subs {
	//
	//	self, ok = sub.(*SlicesFirst[Value])
	//	if ok && self == n {
	//		continue
	//	}
	//
	//	conv, ok = sub.(ConversionT[Value])
	//	if ok && self == n {
	//		continue
	//	}
	//
	//	result, ok, err = conv.ConvertT(value)
	//	if ok || err != nil {
	//		return
	//	}
	//}

	return
}

func (n *SlicesFirst[Value]) convertMode(value any) (slicesFirstMode, bool) {

	switch value.(type) {

	case Value:
		return slicesFirstModeType, true

	case []Value:
		return slicesFirstModeSliceType, true

	case []any:
		return slicesFirstModeSliceAny, true

	}

	refValue := reflect.TypeOf(value)

	switch refValue.Kind() {

	case reflect.Array, reflect.Slice:
		return slicesFirstModeAnyList, true

	default:
		ok := n.ConvertableSub(value)
		if ok {
			return slicesFirstModeAnyConvertible, true
		}
	}

	return slicesFirstModeInvalid, false
}

//func (n *SlicesFirst[Value]) Converter1(value any, build bool) (ok bool, convertible HelperCurryConditionReturn[Value]) {
//
//	switch asserted := value.(type) {
//
//	case Value:
//		return true, HelperCurryCondition(build, asserted, n.ConvertValue)
//
//	case []Value:
//		return true, HelperCurryCondition(build, asserted, n.ConvertSliceValue)
//
//	case []any:
//		return true, HelperCurryCondition(build, asserted, n.ConvertSliceAny)
//
//	case any:
//		refValue := reflect.ValueOf(asserted)
//		switch refValue.Kind() {
//		case reflect.Array, reflect.Slice:
//			return true, HelperCurryCondition(build, refValue, n.ConvertReflectValue)
//		}
//
//		if n.Conversion().IsConvertible(value) {
//			return true, HelperCurryCondition(build, value, n.ConvertItemAny)
//		}
//	}
//
//	return false, nil
//}

func (n *SlicesFirst[Value]) ConvertT(value any) (Value, bool, error) {

	var empty Value

	mode, ok := n.convertMode(value)
	if !ok {

		return empty, false, nil
	}

	switch mode {

	case slicesFirstModeType:
		return n.ConvertValue(value.(Value))

	case slicesFirstModeSliceType:
		return n.ConvertSliceValue(value.([]Value))

	case slicesFirstModeSliceAny:
		return n.ConvertSliceAny(value.([]any))

	case slicesFirstModeAnyList:
		return n.ConvertReflectValue(reflect.ValueOf(value))

	case slicesFirstModeAnyConvertible:
		return n.ConvertItemAny(value)

	case slicesFirstModeInvalid:
		return empty, false, nil
	default:
		return empty, false, nil
	}
}

//func (n *SlicesFirst[Value]) ConvertT2(value any) (result Value, ok bool, err error) {
//
//	convertible, fn := n.Converter1(value, true)
//
//	if convertible {
//
//		return fn()
//	}
//
//	err = errors.NewType(reflect.TypeOf(result), reflect.TypeOf(value), nil)
//	return
//
//}

func (n *SlicesFirst[Value]) ConvertValue(value Value) (Value, bool, error) {

	return value, true, nil
}

func (n *SlicesFirst[Value]) ConvertSliceValue(values []Value) (result Value, ok bool, err error) {

	if len(values) > 0 {
		return values[0], true, nil
	}

	return
}

func (n *SlicesFirst[Value]) ConvertItemAny(value any) (result Value, ok bool, err error) {

	result, ok = value.(Value)
	if ok {
		return
	}

	return n.ConvertSub(value)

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
