package conversion

import (
	"slices"
)

type ConversionsTyped[Type any] []ConversionT[Type]

func (this ConversionsTyped[Type]) IsTarget(value any) (ok bool) {

	_, ok = value.(Type)
	return ok
}

func (this ConversionsTyped[Type]) Target() any {

	var target Type
	return target
}

func (this *ConversionsTyped[Type]) AddConversions(convertibles []Conversion) {

	filtered := FiltersT[Type](convertibles, nil)
	*this = slices.Clip(append(*this, filtered...))
}

func (this *ConversionsTyped[Type]) SetConversions(convertibles []Conversion) {

	*this = FiltersT[Type](convertibles, nil)

}

func (this ConversionsTyped[Type]) Conversions() []Conversion {

	result := make([]Conversion, 0, len(this))

	for _, item := range this {
		result = append(result, item)
	}

	return result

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

	for _, parser := range this {

		if !parser.CanConvert(value) {
			continue
		}

		result, ok, err = parser.ConvertT(value)
		if ok || err != nil {
			return
		}
	}

	return
}
