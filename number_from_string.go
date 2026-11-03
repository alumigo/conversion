package conversion

import (
	"github.com/alumigo/number"
)

//type NumberFromString[Value number.Number] struct {
//	ComposeTargetType[Value]
//	ComposeIterableSelf[Conversion[string, Value]]
//	ComposeConvertToType[string, Value]
//	ComposeAcceptType[string]
//}

func NewNumberFromString[Value number.Number]() *NumberFromStringCallback[Value] {

	//result := &NumberFromString[Value]{}
	//
	//result.ComposeIterableSelf.Conversion = result
	//result.ComposeConvertToType.Conversion = result

	return NewNumberFromStringCallback(number.ParseString[Value])
}

//func (n *NumberFromString[Value]) Convert(value string) (result Value, ok bool, err error) {
//
//	if len(value) == 0 {
//		return
//	}
//
//	result, err = number.ParseString[Value](value)
//	return result, err == nil, err
//
//}
