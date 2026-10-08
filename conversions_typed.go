package conversion

import (
	"slices"

	"github.com/samber/lo"
)

type ConversionsTyped[Type any] []ConversionT[Type]

//func (this ConversionsT[Type]) ConversionLength() int {
//
//	return len(this)
//}

func (this ConversionsTyped[Type]) IsTarget(value any) (ok bool) {

	_, ok = value.(Type)
	return ok
}

func (this *ConversionsTyped[Type]) Add(convertibles []Conversion) {

	filtered := FiltersT[Type](convertibles, nil)
	*this = slices.Clip(append(*this, filtered...))
}

func (this *ConversionsTyped[Type]) Set(convertibles []Conversion) {

	*this = FiltersT[Type](convertibles, nil)

}

func (this ConversionsTyped[Type]) Conversions() []Conversion {

	return lo.Map(this, func(item ConversionT[Type], _ int) Conversion {
		return item
	})
}

func (this ConversionsTyped[Type]) CanConvert(value any) (ok bool) {

	for _, parser := range this {
		ok = parser.CanConvert(value)
		if ok {
			return
		}
	}

	return
}

func (this ConversionsTyped[Value]) Convert(value any) (any, bool, error) {

	return this.ConvertT(value)
}

func (this ConversionsTyped[Type]) ConvertT(value any) (result Type, ok bool, err error) {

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
