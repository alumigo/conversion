package conversion

func ConvertAnyToTarget[T any](
	conversion ConversionAny,
	value any,
) (result T, ok bool, err error) {

	var target Target[T]
	var data any

	for conv := range conversion.IterateAny {

		target, ok = conv.(Target[T])
		if !ok {
			continue
		}

		data, ok, err = target.(ConversionAny).ConvertAny(value)
		if err != nil {
			return
		}
		if ok {
			result, ok = target.ToTarget(data)
			if ok {
				return result, ok, nil
			}
		}
	}

	return

}
