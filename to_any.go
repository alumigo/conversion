package conversion

import (
	"reflect"
)

type ToAny struct {
	Conversion
}

func NewToAny(conversion Conversion) *ToAny {

	return &ToAny{
		Conversion: conversion,
	}
}

func (this *ToAny) ToResult(value any) (any, bool) {

	return value, true
}

func (this *ToAny) Result() (result any) {

	return result
}

func (this *ToAny) TargetType() reflect.Type {

	var zero any
	return reflect.TypeOf(&zero).Elem()
}

func (this *ToAny) Convert(value any) (any, bool, error) {

	return this.Conversion.Convert(value)

}

func (this *ToAny) ConvertT(value any) (any, bool, error) {

	return this.Conversion.Convert(value)
}
