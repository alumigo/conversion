package conversion

type ToPointer[From, Value any] struct {
	conversion Conversion[From, Value]

	ComposeTargetType[*Value]
	ComposeConvertToType[From, *Value]
	ComposeIterableSelf[Conversion[From, *Value]]
}

func NewToPointer[From, Value any](
	conversion Conversion[From, Value],
) *ToPointer[From, Value] {

	result := &ToPointer[From, Value]{
		conversion: conversion,
	}
	result.ComposeConvertToType.Conversion = result
	result.ComposeIterableSelf.Conversion = result

	return result

}

func (this *ToPointer[From, Value]) Accept(value From) bool {

	return this.conversion.Accept(value)
}

func (this *ToPointer[From, Value]) AcceptAny(value any) bool {

	return this.conversion.AcceptAny(value)
}

func (this *ToPointer[From, Value]) Convert(value From) (*Value, bool, error) {

	ptrResult, ok, err := this.conversion.Convert(value)
	if !ok || err != nil {

		return nil, ok, err
	}

	return &ptrResult, true, nil
}
