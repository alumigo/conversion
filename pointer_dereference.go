package conversion

type PointerDereference[Value any] struct {
	conversion Conversion[*Value, *Value]
	//ComposeConvertTo[Value]

	ComposeTargetType[*Value]
	ComposeConvertToType[*Value, Value]
}

func NewPointerDereference[Value any](
	conversion Conversion[*Value, *Value],
) *PointerDereference[Value] {

	result := &PointerDereference[Value]{
		conversion: conversion,
	}
	result.ComposeConvertToType.Conversion = result

	//result.ComposeConvertTo = ComposeConvertTo[Value]{
	//	ComposeConversionPart: result,
	//}
	return result

}

func (n *PointerDereference[Value]) AcceptAny(value any) bool {

	return n.conversion.AcceptAny(value)
}

func (n *PointerDereference[Value]) Convert(value *Value) (Value, bool, error) {

	var result Value

	ptrResult, ok, err := n.conversion.Convert(value)
	if !ok || err != nil {

		return result, ok, err
	}

	if ptrResult == nil {

		return result, false, nil
	}

	return *ptrResult, true, nil
}
