package conversion

import (
	"reflect"
)

type SliceFromList[TS ~[]T, T any] struct {
	ComposeTargetType[TS]
	ComposeIterableSelf[Conversion[any, TS]]

	itemConversion *[]ConversionAny
}

func NewSliceFromList[TS ~[]T, T any](
	itemConversion ...ConversionAny,
) *SliceFromList[TS, T] {

	return NewSliceFromListBind[TS, T](&itemConversion)
}

func NewSliceFromListBind[TS ~[]T, T any](
	itemConversion *[]ConversionAny,
) *SliceFromList[TS, T] {

	result := &SliceFromList[TS, T]{
		itemConversion: itemConversion,
	}

	result.ComposeIterableSelf.Conversion = result

	return result
}

func (this *SliceFromList[TS, T]) AcceptAny(value any) bool {

	return this.Accept(value)

}

func (this *SliceFromList[TS, T]) Accept(value any) bool {

	_, ok := value.(TS)
	if ok {
		return true
	}

	rt := reflect.TypeOf(value)
	if rt == nil {
		return false
	}

	switch rt.Kind() {
	case reflect.Array, reflect.Slice:
		return true
	default:
		return false
	}
}

func (this *SliceFromList[TS, T]) ConvertAny(value any) (any, bool, error) {

	return this.Convert(value)
}

func (this *SliceFromList[TS, T]) Convert(value any) (TS, bool, error) {

	asserted, ok := value.(TS)
	if ok {
		return asserted, true, nil
	}

	if !this.Accept(value) {
		return nil, false, nil
	}

	rv := reflect.ValueOf(value)

	l := rv.Len()
	results := make(TS, 0, l)

	for i := range l {

		item := rv.Index(i).Interface()
		converted, ok, err := ConvertAnyToTarget[T](*this.itemConversion, item)
		if !ok || err != nil {
			return nil, ok, err
		}

		results = append(results, converted)
	}

	return results, true, nil
}
