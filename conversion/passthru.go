package conversion

import (
	"github.com/aeralia/errors/errors"
	"reflect"
)

type Passthru[Value any] struct {
}

func NewPassthru[Value any]() *Passthru[Value] {
	return &Passthru[Value]{}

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
