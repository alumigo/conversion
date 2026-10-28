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

}
