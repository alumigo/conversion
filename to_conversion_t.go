package conversion

func ToConversionT[Type any](conversions []Conversion) []ConversionT[Type] {

	result := make([]ConversionT[Type], 0, len(conversions))

	for _, val := range conversions {

		target, ok := val.(ConversionT[Type])

		if ok {

			result = append(result, target)
		}
	}

	return result

}
