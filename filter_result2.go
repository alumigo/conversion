package conversion

func FilterResult2[R any](conversion ConversionAny) ConversionsAny {

	results := make(ConversionsAny, 0)
	var r R

	for value := range conversion.IterateAny {

		_, ok := value.(Target[R])
		if ok {
			results = append(results, value)
			continue
		}

		_, ok = value.ToTargetAny(r)
		if ok {
			results = append(results, value)
			continue
		}
	}

	return results
}
