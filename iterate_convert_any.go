package conversion

func IterateConvertAny[C ConversionAny](iterable []C, value any) (any, bool, error) {

	for i := range iterable {

		if !iterable[i].AcceptAny(value) {
			continue
		}

		result, ok, err := iterable[i].ConvertAny(value)

		if ok || err != nil {
			return result, ok, err
		}
	}

	return nil, false, nil
}
