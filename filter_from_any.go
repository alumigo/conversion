package conversion

import "github.com/gookit/goutil/arrutil"

func FiltersFromAny[From any, To any](
	convertibles []ConversionAny,
	extra func(ConversionAny) (Conversion[From, To], bool),
) []Conversion[From, To] {

	return arrutil.Map(convertibles, func(input ConversionAny) (target Conversion[From, To], ok bool) {

		target, ok = input.(Conversion[From, To])
		if ok {
			return
		}

		target, ok = NewWrapAssertTarget[From, To](input)
		if ok {
			return
		}

		if extra != nil {
			return extra(input)
		}

		return
	})
}
