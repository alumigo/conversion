package conversion

import (
	"slices"

	"github.com/samber/lo"
)

type ConversionsT[Type any] []ConversionT[Type]

//func (this *ConversionsT[Type]) FilterConversions(convertibles []Conversion) []ConversionT[Type] {
//
//	return arrutil.Map(convertibles, func(input Conversion) (target ConversionT[Type], ok bool) {
//
//		target, ok = input.(ConversionT[Type])
//		if !ok {
//
//			return NewWrapAssertTarget[Type](input)
//
//		}
//
//		return
//	})
//}

func (this ConversionsT[Type]) ConversionLength() int {

	return len(this)
}

func (this ConversionsT[Type]) IsTarget(value any) (ok bool) {

	_, ok = value.(Type)
	return ok
}

func (this *ConversionsT[Type]) AddConversions(convertibles []Conversion) {

	filtered := FiltersT[Type](convertibles, nil)
	*this = slices.Clip(append(*this, filtered...))
}

func (this *ConversionsT[Type]) SetConversions(convertibles []Conversion) {

	*this = FiltersT[Type](convertibles, nil)

}

func (this ConversionsT[Type]) Conversions() []Conversion {

	return lo.Map(this, func(item ConversionT[Type], _ int) Conversion {
		return item
	})
}

func (this ConversionsT[Type]) CanConvert(value any) (ok bool) {

	for _, parser := range this {
		ok = parser.CanConvert(value)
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
	//if len(this) == 0 {
	//	return
	//}

	for _, parser := range this {

		result, ok, err = parser.ConvertT(value)
		if ok || err != nil {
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
