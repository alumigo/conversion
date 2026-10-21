package conversion

import (
	"reflect"
)

type SliceFromList[TS ~[]T, T any] struct {
	ComposeTargetType[TS]
	ComposeIterableSelf[Conversion[any, TS]]

	Conversion ConversionAny
}

func NewSliceFromList[TS ~[]T, T any](
	conversion ConversionAny,
) *SliceFromList[TS, T] {

	result := &SliceFromList[TS, T]{
		Conversion: conversion,
	}

	result.ComposeIterableSelf.Conversion = result

	return result
}

func (this *SliceFromList[TS, T]) AcceptAny(value any) bool {

	return this.Accept(value)

}

func (this *SliceFromList[TS, T]) Accept(value any) bool {

	rt := reflect.TypeOf(value)
	if rt == nil {
		return false
	}

	switch rt.Kind() {
	case reflect.Array, reflect.Slice:
		return true
	default:
		return false
	}
}

func (this *SliceFromList[TS, T]) ConvertAny(value any) (any, bool, error) {

	return this.Convert(value)
}

func (this *SliceFromList[TS, T]) Convert(value any) (TS, bool, error) {

	if this.Conversion == nil {
		return nil, false, nil
	}

	if !this.Accept(value) {
		return nil, false, nil
	}

	rv := reflect.ValueOf(value)

	l := rv.Len()
	results := make(TS, 0, l)

	for i := range l {

		item := rv.Index(i).Interface()
		//return ConvertAnyToTarget[T](this.Conversion, item)
		//converted, ok, err := this.Conversion.Convert(item)
		converted, ok, err := ConvertAnyToTarget[T](this.Conversion, item)
		if !ok || err != nil {
			return nil, ok, err
		}

		results = append(results, converted)
	}

	return results, true, nil
}
