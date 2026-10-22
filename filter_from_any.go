package conversion

func FiltersFromAny[From any, To any](
	convertibles []ConversionAny,
	extra func(ConversionAny) (Conversion[From, To], bool),
) []Conversion[From, To] {

	result := make([]Conversion[From, To], 0, len(convertibles))

	var target Conversion[From, To]
	var ok bool

	for _, convertible := range convertibles {

		target, ok = convertible.(Conversion[From, To])
		if ok {
			result = append(result, target)
			continue
		}

		target, ok = NewWrapAssertTarget[From, To](convertible)
		if ok {
			result = append(result, target)
			continue
		}

		if extra != nil {
			target, ok = extra(convertible)
			if ok {
				result = append(result, target)
				continue
			}
		}

	}

	return result
	//
	//return arrutil.Map(convertibles, func(input ConversionAny) (target Conversion[From, To], ok bool) {
	//
	//	//var _ encoding.TextUnmarshaler = time.Time{}
	//
	//	target, ok = input.(Conversion[From, To])
	//	if ok {
	//		return
	//	}
	//
	//	target, ok = NewWrapAssertTarget[From, To](input)
	//	if ok {
	//		return
	//	}
	//
	//	if extra != nil {
	//		return extra(input)
	//	}
	//
	//	return
	//})
}
