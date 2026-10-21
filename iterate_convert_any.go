package conversion

import "iter"

func IterateConvertAny[C ConversionAny](iterable iter.Seq[C], value any) (any, bool, error) {

	for parser := range iterable {

		if !parser.AcceptAny(value) {
			continue
		}

		result, ok, err := parser.ConvertAny(value)

		if ok || err != nil {
			return result, ok, err
		}
	}

	return nil, false, nil
}
