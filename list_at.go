package conversion

import (
	"reflect"
)

type listAtMode int

const (
	listAtModeInvalid listAtMode = iota
	listAtModeEqual
	listAtModeSlice
	listAtModeReflection
)

type ListAt[Type any] struct {
	ComposeConvertToType[any, Type]
	ComposeTargetType[Type]
	ComposeIterableSelf[Conversion[any, Type]]

	conversions *[]ConversionAny
	index       int
}

func NewListAtDefault[Type any](
	index int,
) *ListAt[Type] {

	var list []ConversionAny
	conversions := &list

	return NewListAtBind[Type](index, conversions)
}

func NewListAt[Type any](
	index int,
	conversions ...ConversionAny,
) *ListAt[Type] {

	return NewListAtBind[Type](index, &conversions)
}

func NewListAtBind[Type any](
	index int,
	conversions *[]ConversionAny,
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

	switch value.(type) {
	case []Type:
		return listAtModeSlice
	case Type:
		return listAtModeEqual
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

	case listAtModeEqual:
		return value.(Type), true, nil

	case listAtModeSlice:

		asserted := value.([]Type)
		if len(asserted) > 0 {
			return asserted[0], true, nil
		}

	case listAtModeReflection:

		rv := reflect.ValueOf(value)
		if rv.Len() > n.index {

			item := rv.Index(n.index).Interface()

			result, ok := n.ToTarget(item)
			if ok {
				return result, true, nil
			}

			return ConvertAnyToTarget[Type](*n.conversions, item)
		}
	}

	var v Type
	return v, false, nil

}
