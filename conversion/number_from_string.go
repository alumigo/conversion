package conversion

import (
	"strconv"

	"github.com/aeralia/number/number"
)

type NumberFromString[Value number.Number] struct {
	ComposeConversion[Value]
}

func NewNumberFromString[Value number.Number]() *NumberFromString[Value] {

	result := &NumberFromString[Value]{}

	result.ComposeConversion = ComposeConversion[Value]{
		ComposeConversionPart: result,
	}

	return result
}

//
//func (n *NumberFromString[Value]) Parsable(value any) (ok bool) {
//
//	_, ok = value.(Value)
//	return ok
//}

func (n *NumberFromString[Value]) CanConvert(value any) (ok bool) {

	switch value.(type) {
	case string, Value:
		return true
	default:
		return false
	}
}

func (n *NumberFromString[Value]) Convert(value any) (result any, ok bool, err error) {

	return n.ConvertT(value)
}

func (n *NumberFromString[Value]) ConvertT(value any) (result Value, ok bool, err error) {

	var str string

	switch asserted := value.(type) {

	case string:
		str = asserted

	case Value:
		return asserted, true, nil

	default:
		return result, false, nil
	}

	switch any(result).(type) {

	case float64:
		var v float64
		v, err = strconv.ParseFloat(str, 64)
		return Value(v), err == nil, err

	case float32:
		var v float64
		v, err = strconv.ParseFloat(str, 32)
		return Value(v), err == nil, err

	case int:
		var v int
		v, err = strconv.Atoi(str)
		return Value(v), err == nil, err

	case int8:
		var v int64
		v, err = strconv.ParseInt(str, 10, 8)
		return Value(v), err == nil, err

	case int16:
		var v int64
		v, err = strconv.ParseInt(str, 10, 16)
		return Value(v), err == nil, err

	case int32:
		var v int64
		v, err = strconv.ParseInt(str, 10, 32)
		return Value(v), err == nil, err

	case int64:
		var v int64
		v, err = strconv.ParseInt(str, 10, 64)
		return Value(v), err == nil, err

	case uint, uint64:
		var v uint64
		v, err = strconv.ParseUint(str, 10, 64)
		return Value(v), err == nil, err

	case uint8:
		var v uint64
		v, err = strconv.ParseUint(str, 10, 8)
		return Value(v), err == nil, err

	case uint16:
		var v uint64
		v, err = strconv.ParseUint(str, 10, 16)
		return Value(v), err == nil, err

	case uint32:
		var v uint64
		v, err = strconv.ParseUint(str, 10, 32)
		return Value(v), err == nil, err

	}

	return

}

//func (n *NumberFromString[Get]) ConvertT(value any) (result Get, _ error) {
//
//	str, ok := value.(string)
//	if ok {
//
//		switch any(result).(type) {
//
//		case float64:
//			v, err := strconv.ParseFloat(str, 64)
//			return Get(v), err
//
//		case float32:
//			v, err := strconv.ParseFloat(str, 32)
//			return Get(v), err
//
//		case int:
//			v, err := strconv.Atoi(str)
//			return Get(v), err
//
//		case int8:
//			v, err := strconv.ParseInt(str, 10, 8)
//			return Get(v), err
//
//		case int16:
//			v, err := strconv.ParseInt(str, 10, 16)
//			return Get(v), err
//
//		case int32:
//			v, err := strconv.ParseInt(str, 10, 32)
//			return Get(v), err
//
//		case int64:
//			v, err := strconv.ParseInt(str, 10, 64)
//			return Get(v), err
//
//		case uint, uint64:
//			v, err := strconv.ParseUint(str, 10, 64)
//			return Get(v), err
//
//		case uint8:
//			v, err := strconv.ParseUint(str, 10, 8)
//			return Get(v), err
//
//		case uint16:
//			v, err := strconv.ParseUint(str, 10, 16)
//			return Get(v), err
//
//		case uint32:
//			v, err := strconv.ParseUint(str, 10, 32)
//			return Get(v), err
//
//		}
//	}
//
//	return result, errors.NewType(reflect.TypeOf(""), reflect.TypeOf(value), nil)
//}
//
//func (n *NumberFromString[Get]) ConvertFloat64(str string) float64 {
//	v, err := strconv.ParseFloat(str, 64)
//	return Get(v), err
//}
//
//func (n *NumberFromString[Get]) ConvertFloat32(str string) float32 {
//	v, err := strconv.ParseFloat(str, 32)
//	return Get(v), err
//}
//
//func (n *NumberFromString[Get]) ConvertInt(str string) int {
//	v, err := strconv.Atoi(str)
//	return Get(v), err
//}
//
//func (n *NumberFromString[Get]) ConvertInt8(str string) int8 {
//	v, err := strconv.ParseInt(str, 10, 8)
//	return Get(v), err
//}
//
//func (n *NumberFromString[Get]) ConvertInt16(str string) int16 {
//	v, err := strconv.ParseInt(str, 10, 16)
//	return Get(v), err
//}
//
//func (n *NumberFromString[Get]) ConvertInt32(str string) int32 {
//	v, err := strconv.ParseInt(str, 10, 32)
//	return Get(v), err
//}
//
//func (n *NumberFromString[Get]) ConvertInt64(str string) int64 {
//	v, err := strconv.ParseInt(str, 10, 64)
//	return Get(v), err
//}
//
//func (n *NumberFromString[Get]) ConvertUintAndUint64(str string) uint64 {
//	v, err := strconv.ParseUint(str, 10, 64)
//	return Get(v), err
//}
//
//func (n *NumberFromString[Get]) ConvertUint8(str string) uint8 {
//	v, err := strconv.ParseUint(str, 10, 8)
//	return Get(v), err
//}
//
//func (n *NumberFromString[Get]) ConvertUint16(str string) uint16 {
//	v, err := strconv.ParseUint(str, 10, 16)
//	return Get(v), err
//}
//
//func (n *NumberFromString[Get]) ConvertUint32(str string) uint32 {
//	v, err := strconv.ParseUint(str, 10, 32)
//	return Get(v), err
//}

//func NumberString[Get number.NumberFromString](value any) (result Get, ok bool, _ error) {
//
//	//singular := NewSlicesFirst[string]()
//	//
//	str, ok := value.(string)
//	if !ok {
//		return result, false, nil
//	}
//
//	//if ok {
//	//
//	//}
//	switch any(result).(type) {
//	case float64:
//		v, err := strconv.ParseFloat(str, 64)
//		return Get(v), err == nil, err
//
//	case float32:
//		v, err := strconv.ParseFloat(str, 32)
//		return Get(v), err == nil, err
//
//	case int:
//		v, err := strconv.Atoi(str)
//		return Get(v), err == nil, err
//
//	case int8:
//		v, err := strconv.ParseInt(str, 10, 8)
//		return Get(v), err == nil, err
//
//	case int16:
//		v, err := strconv.ParseInt(str, 10, 16)
//		return Get(v), err == nil, err
//
//	case int32:
//		v, err := strconv.ParseInt(str, 10, 32)
//		return Get(v), err == nil, err
//
//	case int64:
//		v, err := strconv.ParseInt(str, 10, 64)
//		return Get(v), err == nil, err
//
//	case uint, uint64:
//		v, err := strconv.ParseUint(str, 10, 64)
//		return Get(v), err == nil, err
//
//	case uint8:
//		v, err := strconv.ParseUint(str, 10, 8)
//		return Get(v), err == nil, err
//
//	case uint16:
//		v, err := strconv.ParseUint(str, 10, 16)
//		return Get(v), err == nil, err
//
//	case uint32:
//		v, err := strconv.ParseUint(str, 10, 32)
//		return Get(v), err == nil, err
//	}
//
//	//result, ok = value.(Get)
//
//	return result, ok, nil
//}
