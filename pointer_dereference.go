package conversion

type PointerDereference[Value any] struct {
	conversion ConversionT[*Value]
	ComposeConversion[Value]
}

func NewPointerDereference[Value any](
	conversion ConversionT[*Value],
) *PointerDereference[Value] {

	result := &PointerDereference[Value]{
		conversion: conversion,
	}

	result.ComposeConversion = ComposeConversion[Value]{
		ComposeConversionPart: result,
	}
	return result

}

func (n *PointerDereference[Value]) CanConvert(value any) bool {

	return n.conversion.CanConvert(value)
}

func (n *PointerDereference[Value]) ConvertT(value any) (Value, bool, error) {

	var result Value

	ptrResult, ok, err := n.conversion.ConvertT(value)
	if !ok || err != nil {

		return result, ok, err
	}

	if ptrResult == nil {

		return result, false, nil
	}

	return *ptrResult, true, nil
}
