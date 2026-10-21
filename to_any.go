package conversion

//import (
//	"reflect"
//)
//
//type ToAny struct {
//	Any
//}
//
//func NewToAny(conversion Any) *ToAny {
//
//	return &ToAny{
//		Any: conversion,
//	}
//}
//
//func (this *ToAny) AssertTo(value any) (any, bool) {
//
//	return value, true
//}
//
//func (this *ToAny) To() (result any) {
//
//	return result
//}
//
//func (this *ToAny) TargetType() reflect.Type {
//
//	var zero any
//	return reflect.TypeOf(&zero).Elem()
//}
//
//func (this *ToAny) Convert(value any) (any, bool, error) {
//
//	return this.Any.Convert(value)
//
//}
//
//func (this *ToAny) ConvertT(value any) (any, bool, error) {
//
//	return this.Any.Convert(value)
//}
