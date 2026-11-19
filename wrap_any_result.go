package conversion

type WrapAnyResult[F any, T any] struct {
	Conversion[F, T]
}

func NewWrapAnyResult[F any, T any](
	conversion Conversion[F, T],
) *WrapAnyResult[F, T] {

	return &WrapAnyResult[F, T]{
		Conversion: conversion,
	}
}

func (this *WrapAnyResult[F, T]) ToTarget(value any) (any, bool) {
	return this.Conversion.ToTarget(value)
}

func (this *WrapAnyResult[F, T]) ZeroTarget() any {
	return this.Conversion.ZeroTarget()
}

//func (this *WrapAnyResult[F, T]) IterateAny(yield func(conversionAny ConversionAny) bool) {
//
//	this.Iterate(func(c Conversion[F, any]) bool {
//		return yield(c)
//	})
//}
//
//func (this *WrapAnyResult[F, T]) Iterate(yield func(Conversion[F, any]) bool) {
//
//	this.Conversion.Iterate(func(conversion Conversion[F, T]) bool {
//
//		return yield(NewWrapAnyResult[F, T](conversion))
//
//	})
//}

func (this *WrapAnyResult[F, T]) Convert(from F) (any, bool, error) {

	return this.Conversion.Convert(from)
}
