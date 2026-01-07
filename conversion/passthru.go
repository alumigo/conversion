package conversion

import (
	"reflect"

	"github.com/aeralia/errors/errors"
)

type Passthru[Value any] struct {
}

func NewPassthru[Value any]() *Passthru[Value] {
	return &Passthru[Value]{}

}

func (n *Passthru[Value]) ConvertAny(value any) (result any, ok bool, err error) {

	return n.Convert(value)
}

func (n *Passthru[Value]) Convertible(value any) (ok bool) {

	_, ok = value.(Value)
	return
}

func (n *Passthru[Value]) Convert(value any) (res Value, ok bool, _ error) {

	res, ok = value.(Value)
	if ok {
		return
	}

	return res, false, errors.NewType(reflect.TypeOf(res), reflect.TypeOf(value), nil)
}
