package conversion

import (
	"reflect"
)

type listAtMode int

const (
	listAtModeInvalid listAtMode = iota
	listAtModeSlice
	listAtModeReflection
)

type ListAt[Type any] struct {
	//convertibles []Conversion
	conversions ConversionAny
	//ComposeConvertTo[Value]
	ComposeConvertToType[any, Type]

	ComposeTargetType[Type]
	//ComposeAcceptAssertAny[Type]
	ComposeIterableSelf[Conversion[any, Type]]

	index int
}

func NewListAtDefault[Type any](
	index int,
) *ListAt[Type] {

	return NewListAt[Type](index, NewWrapFromAny[Type, Type](NewPassthru[Type]()))
}

func NewListAt[Type any](
	index int,
	conversions ConversionAny,
) *ListAt[Type] {

	result := &ListAt[Type]{
		index:       index,
		conversions: conversions,
	}

	result.ComposeConvertToType.Conversion = result
	result.ComposeIterableSelf.Conversion = result

	return result
}

func (n *ListAt[Type]) AcceptAny(value any) bool {

	return n.Accept(value)
}

func (n *ListAt[Type]) Accept(value any) bool {

	return n.paramMode(value) != listAtModeInvalid
}

func (n *ListAt[Type]) paramMode(value any) listAtMode {

	_, ok := value.([]Type)
	if ok {
		return listAtModeSlice
	}

	rt := reflect.TypeOf(value)
	if rt == nil {
		return listAtModeInvalid
	}

	switch rt.Kind() {
	case reflect.Array, reflect.Slice:
		return listAtModeReflection
	default:
		return listAtModeInvalid
	}
}

func (n *ListAt[Type]) ConvertAny(value any) (any, bool, error) {

	return n.Convert(value)
}

func (n *ListAt[Type]) Convert(value any) (Type, bool, error) {

	switch n.paramMode(value) {

	case listAtModeInvalid:

	case listAtModeSlice:

		slice := value.([]Type)

		if len(slice) > n.index {
			return ConvertAnyToTarget[Type](n.conversions, slice[n.index])
		}

	case listAtModeReflection:

		rv := reflect.ValueOf(value)
		if rv.Len() > n.index {

			item := rv.Index(n.index).Interface()
			return ConvertAnyToTarget[Type](n.conversions, item)
		}
	}

	var v Type
	return v, false, nil

}
