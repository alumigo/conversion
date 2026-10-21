package conversion

import (
	"github.com/alumigo/number"
)

type NumberFromString[Value number.Number] struct {
	ComposeTargetType[Value]
	ComposeIterableSelf[Conversion[any, Value]]
}

func NewNumberFromString[Value number.Number]() *NumberFromString[Value] {

	result := &NumberFromString[Value]{}

	//result.ComposeConvertAny.Conversion = result
	result.ComposeIterableSelf.Conversion = result

	return result
}

func (n *NumberFromString[Value]) AcceptAny(value any) (ok bool) {

	switch value.(type) {
	case string, Value:
		return true
	default:
		return false
	}
}
func (n *NumberFromString[Value]) Accept(value any) (ok bool) {

	return n.AcceptAny(value)
}

//func (n *NumberFromString[Value]) ConvertAny(value any) (any, bool, error) {
//
//	return n.ConvertTo(value)
//}
//
//func (n *NumberFromString[Value]) ConvertFrom(value string) (any, bool, error) {
//
//	return n.ConvertFromTo(value)
//}

func (n *NumberFromString[Value]) ConvertAny(value any) (any, bool, error) {

	return n.Convert(value)
}

func (n *NumberFromString[Value]) Convert(value any) (_ Value, _ bool, _ error) {

	str, ok := value.(string)
	if !ok {
		return
	}

	result, err := number.ParseString[Value](str)
	return result, err == nil, err

}
