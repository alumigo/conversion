package conversion

import (
	"github.com/gookit/goutil/arrutil"
	"github.com/samber/lo"
)

type Conversions[Type any] []Conversion[Type]

func (this Conversions[Type]) AppendConvertibles(convertibles []Convertible) []Conversion[Type] {

	conversions := arrutil.Map(convertibles, func(input Convertible) (target Conversion[Type], find bool) {

		target, find = input.(Conversion[Type])
		return
	})

	return append(this, conversions...)
}

func (this Conversions[Type]) Convertible() []Convertible {

	return lo.Map(this, func(item Conversion[Type], _ int) Convertible {
		return item
	})
}

func (this Conversions[Type]) IsConvertible(value any) (ok bool) {

	for _, parser := range this {
		ok = parser.Convertible(value)
		if ok {
			return
		}
	}

	return
}

func (this Conversions[Type]) Convert(value any) (result Type, ok bool, err error) {

	// TODO ADD ZERO CONVERSION ON SAME TYPE

	if result, ok = value.(Type); ok {
		return
	}

	for _, parser := range this {

		//if !parser.Convertible(value) {
		//	continue
		//}

		result, ok, err = parser.Convert(value)
		if ok {
			return
		}
		if err != nil {
			return
		}
	}

	return
}

//func (receiver conversions[data]) Call(value any) (result data, ok bool) {
//
//	for _, parse := range receiver {
//		result, ok = parse(value)
//		if ok {
//			return result, ok
//		}
//	}
//	return result, false
//}
