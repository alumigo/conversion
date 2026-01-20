package conversion

import (
	"github.com/gookit/goutil/arrutil"
	"github.com/samber/lo"
)

type ConversionsT[Type any] []ConversionT[Type]

func (this *ConversionsT[Type]) FilterConversions(convertibles []Conversion) []ConversionT[Type] {

	return arrutil.Map(convertibles, func(input Conversion) (target ConversionT[Type], find bool) {

		target, find = input.(ConversionT[Type])
		return
	})
}

func (this *ConversionsT[Type]) AddConversions(convertibles []Conversion) {

	*this = append(*this, this.FilterConversions(convertibles)...)
}

func (this *ConversionsT[Type]) SetConversions(convertibles []Conversion) {

	*this = this.FilterConversions(convertibles)

}

func (this ConversionsT[Type]) Conversions() []Conversion {

	return lo.Map(this, func(item ConversionT[Type], _ int) Conversion {
		return item
	})
}

func (this ConversionsT[Type]) Convertible(value any) (ok bool) {

	for _, parser := range this {
		ok = parser.Convertible(value)
		if ok {
			return
		}
	}

	return
}

func (this ConversionsT[Value]) Convert(value any) (any, bool, error) {

	return this.ConvertT(value)
}

func (this ConversionsT[Type]) ConvertT(value any) (result Type, ok bool, err error) {

	result, ok = value.(Type)
	if ok {
		return
	}

	for _, parser := range this {

		//if !parser.Conversion(value) {
		//	continue
		//}

		result, ok, err = parser.ConvertT(value)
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
