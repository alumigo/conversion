package conversion

import "github.com/alumigo/errors"

type WrapAssertTarget[From any, To any] struct {
	ConversionAny ConversionAny
	ComposeConvertToType[From, To]
	ComposeIterableSelf[Conversion[From, To]]
	ComposeAcceptAnyToType[From]
}

func NewWrapAssertTargetSource[From any](conversion ConversionAny) bool {

	var source From
	// check if From is any
	// skip accept if From is any
	if any(nil) == any(source) {
		return true
	}

	if conversion.AcceptAny(source) {
		return true
	}

	return false
}

func NewWrapAssertTargetTargetParam[To any](conversion ConversionAny) bool {

	zeroTarget := conversion.ZeroTargetAny()
	_, ok := zeroTarget.(To)
	if ok {
		return true
	}

	var target To
	_, ok = conversion.ToTargetAny(target)
	if ok {
		return true
	}

	return false
}

func NewWrapAssertTarget[From any, To any](
	conversion ConversionAny,
) (*WrapAssertTarget[From, To], bool) {

	if !NewWrapAssertTargetSource[From](conversion) || !NewWrapAssertTargetTargetParam[To](conversion) {
		return nil, false
	}
	//var source From
	//var target To
	//
	//zeroTarget := conversion.ZeroTargetAny()
	//_, ok := zeroTarget.(To)
	//if !ok {
	//	return nil, false
	//}
	//
	//_, ok = conversion.ToTargetAny(target)
	//if !ok {
	//	return nil, false
	//}
	//
	//// check if From is any
	//// skip accept if From is any
	//sourceAny := any(nil) == any(source)
	//if !sourceAny {
	//	ok = conversion.AcceptAny(source)
	//	if !ok {
	//		return nil, false
	//	}
	//}

	result := &WrapAssertTarget[From, To]{
		ConversionAny: conversion,
	}
	result.ComposeAcceptAnyToType.Conversion = result
	result.ComposeIterableSelf.Conversion = result
	result.ComposeConvertToType.Conversion = result

	return result, true

}

func (this *WrapAssertTarget[From, To]) ToTargetAny(any any) (any, bool) {

	return this.ToTarget(any)
}

func (this *WrapAssertTarget[From, To]) ToTarget(val any) (result To, ok bool) {

	var value any
	value, ok = this.ConversionAny.ToTargetAny(val)
	if !ok {
		return result, ok
	}

	result, ok = value.(To)
	return result, ok

}

func (this *WrapAssertTarget[From, To]) ZeroTarget() To {

	return this.ConversionAny.ZeroTargetAny().(To)
}

func (this *WrapAssertTarget[From, To]) ZeroTargetAny() any {

	return this.ZeroTarget()
}

func (this *WrapAssertTarget[From, To]) Accept(value From) (ok bool) {

	return this.ConversionAny.AcceptAny(value)
}

func (this *WrapAssertTarget[From, To]) ConvertAny(value any) (result any, ok bool, err error) {

	var asserted From
	asserted, ok = value.(From)
	if !ok {
		return result, false, nil
	}

	return this.Convert(asserted)
}

func (this *WrapAssertTarget[From, To]) Convert(value From) (result To, ok bool, err error) {

	var converted any
	converted, ok, err = this.ConversionAny.ConvertAny(value)
	if !ok || err != nil {
		return result, false, err
	}

	//result, ok = converted.(To)
	//if ok {
	//	return result, ok, nil
	//}

	var target any
	target, ok = this.ConversionAny.ToTargetAny(converted)
	if ok {
		result, ok = target.(To)
		if ok {
			return result, true, nil
		}
	}

	return result, false, errors.NewTypeFromValue(result, converted)

}
