package conversion_type

import (
	"reflect"

	"github.com/aeralia/conversion/conversion"
	errors2 "github.com/aeralia/conversion/errors"
	"github.com/gookit/goutil/arrutil"
)

type Reflections []Reflection

func (receiver Reflections) FilterConvertiblesType(p reflect.Type) Reflections {

	return arrutil.Filter(receiver, func(v Reflection) bool {
		return v.ConvertibleType(p)
	})
}

func (receiver Reflections) ConvertibleType(p reflect.Type) bool {

	for _, parser := range receiver {
		if parser.ConvertibleType(p) {
			return true
		}
	}
	return false
}
func (receiver Reflections) Convertible(p any) bool {

	for _, parser := range receiver {
		if parser.Convertible(p) {
			return true
		}
	}
	return false
}

func (receiver Reflections) ConvertAny(value any) (result any, ok bool, err error) {

	for _, parser := range receiver {

		//if parser.Convertible(value) {

		result, ok, err = parser.ConvertAny(value)
		if ok || err != nil {
			return
		}
		//if err != nil {
		//	return
		//}
		//}
	}

	err = errors2.NewUnsupportedTypeConversion(reflect.TypeOf(result), reflect.TypeOf(value), nil)
	return value, false, err
}

func ReflectionsAppend[Type any](reflects Reflections, parser conversion.Conversion[Type]) Reflections {

	return append(reflects, NewReflectionFromConversion(parser))
}

func ReflectionsPrepend[Type any](reflects Reflections, parser conversion.Conversion[Type]) Reflections {

	return append([]Reflection{NewReflectionFromConversion(parser)}, reflects...)
}
