package conversion_type

import (
	"github.com/aeralia/conversion/conversion"
	"reflect"
)

type ReflectionFromConversion[Data any] struct {
	conversion.Conversion[Data]
	types reflect.Type
}

func NewReflectionFromConversion[Data any](conversion conversion.Conversion[Data]) *ReflectionFromConversion[Data] {

	return &ReflectionFromConversion[Data]{
		Conversion: conversion,
		types:      reflect.TypeOf(*new(Data)),
	}
}

//func (t *ReflectionFromConversion[Data]) ConvertAny(value any) (any, bool, error) {
//
//	return t.GetConversion.Convert(value)
//}

func (t *ReflectionFromConversion[Data]) Unwrap() any {

	return t.Conversion
}

func (t *ReflectionFromConversion[Data]) Type() reflect.Type {

	return t.types
}

func (t *ReflectionFromConversion[Data]) ConvertibleType(r reflect.Type) bool {

	return t.Convertible(reflect.Zero(r).Interface())
}
