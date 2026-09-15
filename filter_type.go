package conversion

import "github.com/gookit/goutil/arrutil"

func FilterType[T ~[]C, C Conversion](conversion T, value any) T {

	return arrutil.Filter(conversion, func(input C) bool {

		return IsTarget(input, value)
	})
}
