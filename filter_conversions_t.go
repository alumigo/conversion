package conversion

import "github.com/gookit/goutil/arrutil"

func FiltersT[Type any](convertibles []Conversion, extra func(Conversion) (ConversionT[Type], bool)) []ConversionT[Type] {

	return arrutil.Map(convertibles, func(input Conversion) (target ConversionT[Type], ok bool) {

		target, ok = input.(ConversionT[Type])
		if ok {
			return
		}

		target, ok = NewWrapAssertTarget[Type](input)
		if ok {
			return
		}

		if extra != nil {
			return extra(input)
		}

		return
	})
}
