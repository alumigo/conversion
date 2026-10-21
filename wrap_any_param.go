package conversion

type WrapFromAny[F any, T any] struct {
	Conversion[F, T]
}

func NewWrapFromAny[F any, T any](
	conversion Conversion[F, T],
) *WrapFromAny[F, T] {

	return &WrapFromAny[F, T]{
		Conversion: conversion,
	}
}

func (this *WrapFromAny[F, T]) Accept(value any) bool {

	asserted, ok := value.(F)
	if ok {
		return this.Conversion.Accept(asserted)
	}
	return ok
}

func (this *WrapFromAny[F, T]) IterateAny(yield func(conversionAny ConversionAny) bool) {

	this.Iterate(func(c Conversion[any, T]) bool {
		return yield(c)
	})
}

func (this *WrapFromAny[F, T]) Iterate(yield func(Conversion[any, T]) bool) {

	this.Conversion.Iterate(func(conversion Conversion[F, T]) bool {

		return yield(NewWrapFromAny[F, T](conversion))

	})
}

func (this *WrapFromAny[F, T]) Convert(from any) (T, bool, error) {

	result, ok, err := this.Conversion.ConvertAny(from)
	return result.(T), ok, err
}
