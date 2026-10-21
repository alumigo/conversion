package conversion

import "github.com/gookit/goutil/arrutil"

func FilterResult[T ~[]C, C ConversionAny](conversion T, value any) T {

	return arrutil.Filter(conversion, func(input C) bool {

		return IsTarget(input, value)
	})
}
