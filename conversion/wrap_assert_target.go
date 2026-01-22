package conversion

import "github.com/aeralia/errors/errors"

type WrapAssertTarget[T any] struct {
	Conversion
}

func NewWrapAssertTarget[T any](
	conversion Conversion,
) (*WrapAssertTarget[T], bool) {

	_, ok := conversion.Target().(T)
	if !ok {
		return nil, false
	}

	result := &WrapAssertTarget[T]{
		Conversion: conversion,
	}
	return result, true

}

func (this *WrapAssertTarget[T]) IsTarget(value any) (ok bool) {

	_, ok = value.(T)
	return ok || this.Conversion.IsTarget(value)
}

func (this *WrapAssertTarget[T]) ConvertT(value any) (result T, ok bool, err error) {

	var converted any
	converted, ok, err = this.Conversion.Convert(value)
	if !ok || err != nil {
		return result, false, err
	}

	result, ok = converted.(T)
	if !ok {
		return result, false, errors.NewTypeFromValue(result, converted, nil)
	}

	return result, ok, nil
}
