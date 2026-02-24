package conversion

import (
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

	result, err = number.ParseString[Value](str)
	return result, err == nil, err

}
