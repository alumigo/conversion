package conversion

import (
	"reflect"

	"github.com/aeralia/errors/errors"
)

type Passthru[Value any] struct {
	ComposeConversion[Value]
}

func NewPassthru[Value any]() *Passthru[Value] {

	result := &Passthru[Value]{}
	result.ComposeConversion = ComposeConversion[Value]{
		ComposeConversionPart: result,
	}
	return result
}

//func (n *Passthru[Value]) Convert(value any) (result any, ok bool, err error) {
//
//	return n.ConvertT(value)
//}

func (n *Passthru[Value]) CanConvert(value any) (ok bool) {

	_, ok = value.(Value)
	return
}

func (n *Passthru[Value]) ConvertT(value any) (res Value, ok bool, _ error) {

	res, ok = value.(Value)
	if ok {
		return
	}

	return res, false, errors.NewType(reflect.TypeOf(res), reflect.TypeOf(value), nil)
}
