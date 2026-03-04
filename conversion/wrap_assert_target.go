package conversion

import (
	"github.com/aeralia/errors/errors"
)

type WrapAssertTarget[T any] struct {
	Conversion
}

func NewWrapAssertTarget[T any](
	conversion Conversion,
) (*WrapAssertTarget[T], bool) {

	_, ok := conversion.Target().(T)
	if !ok {

		var val T
		ok = IsTarget(conversion, val)
		if !ok {
			return nil, false
		}
	}
	//reflect.TypeOf()
	result := &WrapAssertTarget[T]{
		Conversion: conversion,
	}
	return result, true

}

func (this *WrapAssertTarget[T]) IsTarget(value any) (ok bool) {

	_, ok = value.(T)
	return ok || IsTarget(this.Conversion, value)
}

func (this *WrapAssertTarget[T]) ConvertT(value any) (result T, ok bool, err error) {

	var converted any
	converted, ok, err = this.Conversion.Convert(value)
	if !ok || err != nil {
		return result, false, err
	}

	//vr := reflect.ValueOf(converted)
	//_ = vr

	result, ok = converted.(T)
	if ok {
		return result, ok, nil
	}

	var target any
	target, ok = this.Conversion.ToTarget(converted)
	if ok {
		result, ok = target.(T)
		if ok {
			return result, true, nil
		}
	}

	return result, false, errors.NewTypeFromValue(result, converted, nil)

}
