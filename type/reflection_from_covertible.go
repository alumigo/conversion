package conversion_type

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/gookit/goutil/arrutil"
)

func ReflectionFromConvertibles(c []conversion.Conversion) []Reflection {

	return arrutil.Map(c, func(input conversion.Conversion) (reflection Reflection, ok bool) {

		reflection, ok = input.(Reflection)
		return
	})
}
