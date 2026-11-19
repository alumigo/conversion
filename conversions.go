package conversion

import "slices"

type Conversions[F any, T any] []Conversion[F, T]

//func (this Conversions[F, T]) AcceptAny(value any) bool {
//
//	asserted, ok := value.(F)
//	if ok {
//		return this.Accept(asserted)
//	}
//	return false
//}
//
//func (this Conversions[F, T]) Accept(value F) bool {
//
//	for _, v := range this {
//
//		ok := v.Accept(value)
//		if ok {
//			return true
//		}
//	}
//
//	return false
//}

// func (this Conversions[F, T]) ZeroTargetAny() any {
//
//		return this.ZeroTarget()
//	}
//
// func (this Conversions[F, T]) ZeroTarget() T {
//
//		var t T
//		return t
//	}
func (this *Conversions[F, T]) AddAny(values ...ConversionAny) {

	filtered := FiltersFromAny[F, T](values, nil)
	*this = slices.Clip(append(*this, filtered...))
}

func (this *Conversions[F, T]) SetAny(values ...ConversionAny) {

	*this = FiltersFromAny[F, T](values, nil)

}

func (this Conversions[F, T]) ToAnys() []ConversionAny {

	result := make([]ConversionAny, len(this))

	for i := range this {
		result[i] = this[i]
	}

	return result
}

func (this *Conversions[F, T]) Add(values ...Conversion[F, T]) {

	*this = append(*this, values...)

}

func (this *Conversions[F, T]) Set(values ...Conversion[F, T]) {

	*this = values

}

//
//func (this Conversions[F, T]) ToTarget(val any) (T, bool) {
//
//	asserted, ok := val.(T)
//	return asserted, ok
//}
//
//func (this Conversions[F, T]) ToTargetAny(val any) (any, bool) {
//
//	return this.ToTarget(val)
//}

// func (this Conversions[F, T]) Iterate(yield func(conversion Conversion[F, T]) bool) {
//
//	for _, value := range this {
//
//		for value2 := range value.Iterate {
//
//			if !yield(value2) {
//				return
//			}
//		}
//	}
//
// }
//
// func (this Conversions[F, T]) IterateAny(fn func(conversion ConversionAny) bool) {
//
//		this.Iterate(func(conversion Conversion[F, T]) bool {
//			return fn(conversion)
//		})
//	}
func (this Conversions[F, T]) ConvertAny(value any) (any, bool, error) {

	return IterateConvertAny(this, value)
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
