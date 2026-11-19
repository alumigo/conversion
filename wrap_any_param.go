package conversion

type WrapAnySource[F any, T any] struct {
	Conversion[F, T]
}

func NewWrapAnySource[F any, T any](
	conversion Conversion[F, T],
) *WrapAnySource[F, T] {

	return &WrapAnySource[F, T]{
		Conversion: conversion,
	}
}

func (this *WrapAnySource[F, T]) Accept(value any) bool {

	asserted, ok := value.(F)
	if ok {
		return this.Conversion.Accept(asserted)
	}
	return ok
}

//func (this *WrapAnySource[F, T]) IterateAny(yield func(conversionAny ConversionAny) bool) {
//
//	this.Iterate(func(c Conversion[any, T]) bool {
//		return yield(c)
//	})
//}
//
//func (this *WrapAnySource[F, T]) Iterate(yield func(Conversion[any, T]) bool) {
//
//	this.Conversion.Iterate(func(conversion Conversion[F, T]) bool {
//
//		return yield(NewWrapAnySource[F, T](conversion))
//
//	})
//}

func (this *WrapAnySource[F, T]) Convert(from any) (T, bool, error) {

	result, ok, err := this.Conversion.ConvertAny(from)
	return result.(T), ok, err
}
