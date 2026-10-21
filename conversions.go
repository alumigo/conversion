package conversion

import "slices"

type Conversions[F any, T any] []Conversion[F, T]

func (this Conversions[F, T]) AcceptAny(value any) bool {

	asserted, ok := value.(F)
	if ok {
		return this.Accept(asserted)
	}
	return false
}

func (this Conversions[F, T]) Accept(value F) bool {

	for _, v := range this {

		ok := v.Accept(value)
		if ok {
			return true
		}
	}

	return false
}

func (this Conversions[F, T]) ZeroTargetAny() any {

	return this.ZeroTarget()
}

func (this Conversions[F, T]) ZeroTarget() T {

	var t T
	return t
}

func (this *Conversions[F, T]) AddAny(convertibles []ConversionAny) {

	filtered := FiltersFromAny[F, T](convertibles, nil)
	*this = slices.Clip(append(*this, filtered...))
}

func (this *Conversions[F, T]) SetAny(convertibles []ConversionAny) {

	*this = FiltersFromAny[F, T](convertibles, nil)

}

func (this *Conversions[F, T]) Add(convertibles []Conversion[F, T]) {

	*this = append(*this, convertibles...)

}

func (this *Conversions[F, T]) Set(convertibles []Conversion[F, T]) {

	*this = convertibles

}

//func (this Conversions[F, T]) ToAny() []ConversionAny {
//
//	results := make([]ConversionAny, len(this))
//
//	for i, value := range this {
//
//		results[i] = value
//	}
//
//	return results
//}

func (this Conversions[F, T]) ToTarget(val any) (T, bool) {

	asserted, ok := val.(T)
	return asserted, ok
}

func (this Conversions[F, T]) ToTargetAny(val any) (any, bool) {

	return this.ToTarget(val)
}

//func (this Conversions[F, T]) ToValue() T {
//
//	var t T
//	return t
//}

func (this Conversions[F, T]) Iterate(yield func(conversion Conversion[F, T]) bool) {

	for _, value := range this {

		for value2 := range value.Iterate {

			if !yield(value2) {
				return
			}
		}
	}

}

func (this Conversions[F, T]) IterateAny(fn func(conversion ConversionAny) bool) {

	this.Iterate(func(conversion Conversion[F, T]) bool {
		return fn(conversion)
	})
}

func (this Conversions[F, T]) ConvertAny(value any) (any, bool, error) {

	return IterateConvertAny(this.Iterate, value)

}

func (this Conversions[F, T]) Convert(value F) (result T, ok bool, err error) {

	if len(this) == 0 {
		return
	}

	for _, parser := range this {

		result, ok, err = parser.Convert(value)

		if ok || err != nil {
			return result, ok, err
		}
	}

	return
}

//func (this ConversionsTo[T]) AddConversionsz(convertibles []To[T]) {
//
//	a := len(this)
//	//any(this).(*Conversions[To[T]]).AddConversions(convertibles)
//}
