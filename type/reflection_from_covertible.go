package conversion_type

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/gookit/goutil/arrutil"
)

func ReflectionFromConvertibles(c []conversion.Convertible) []Reflection {

	return arrutil.Map(c, func(input conversion.Convertible) (reflection Reflection, ok bool) {

		reflection, ok = input.(Reflection)
		return
	})
}
