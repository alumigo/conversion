package conversion

type PointerDereference[From, Value any] struct {
	conversion Conversion[From, *Value]

	ComposeTargetType[Value]
	ComposeConvertToType[From, Value]
	ComposeIterableSelf[Conversion[From, Value]]
}

func NewPointerDereference[From, Value any](
	conversion Conversion[From, *Value],
) *PointerDereference[From, Value] {

	result := &PointerDereference[From, Value]{
		conversion: conversion,
	}
	result.ComposeConvertToType.Conversion = result
	result.ComposeIterableSelf.Conversion = result

	return result

}

func (this *PointerDereference[From, Value]) Accept(value From) bool {

	return this.conversion.Accept(value)
}

func (this *PointerDereference[From, Value]) AcceptAny(value any) bool {

	return this.conversion.AcceptAny(value)
}

func (this *PointerDereference[From, Value]) Convert(value From) (Value, bool, error) {

	var result Value

	switch assert := any(value).(type) {

	case Value:
		return assert, true, nil

	case *Value:
		if assert == nil {
			return result, false, nil
		}
		return *assert, true, nil
	}

	ptrResult, ok, err := this.conversion.Convert(value)
	if !ok || err != nil {

		return result, ok, err
	}

	if ptrResult == nil {

		return result, false, nil
	}

	return *ptrResult, true, nil
}
