package conversion

func FilterResultFromValue[T ~[]C, C ConversionAny](
	conversion T,
	value any,
	extraFilter func(ConversionAny, any) bool,
) T {

	results := make(T, 0, len(conversion))

	for _, conv := range conversion {

		if IsTarget(conv, value) {
			results = append(results, conv)
			continue
		}

		if extraFilter != nil && extraFilter(conv, value) {
			results = append(results, conv)
			continue
		}
	}

	return results
}
