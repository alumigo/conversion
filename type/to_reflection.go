package conversion_type

import (
	"reflect"

	"github.com/aeralia/conversion/conversion"
)

type ReflectionFromConversion[Data any] struct {
	conversion.ConversionT[Data]
	types reflect.Type
}

func NewReflectionFromConversion[Data any](conversion conversion.ConversionT[Data]) *ReflectionFromConversion[Data] {

	return &ReflectionFromConversion[Data]{
		ConversionT: conversion,
		types:       reflect.TypeOf(*new(Data)),
	}
}

//func (t *ReflectionFromConversion[Data]) ConvertT(value any) (any, bool, error) {
//
//	return t.GetConversion.ConvertT(value)
//}

func (t *ReflectionFromConversion[Data]) Unwrap() any {

	return t.ConversionT
}

func (t *ReflectionFromConversion[Data]) Type() reflect.Type {

	return t.types
}

func (t *ReflectionFromConversion[Data]) ConvertibleType(r reflect.Type) bool {

	return t.Convertible(reflect.Zero(r).Interface())
}
