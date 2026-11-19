package conversion

import "github.com/alumigo/container"

// ContainerGet
// convert .Get() value from an interface container.GetAny
// or directly convert given value as fallback
type ContainerGet[T any] struct {
	ComposeTargetType[bool]
	ComposeIterableSelf[Conversion[container.GetAny, T]]

	Value *[]ConversionAny
}

func NewContainerGet[T any](
	value *[]ConversionAny,
) *ContainerGet[T] {

	result := &ContainerGet[T]{
		Value: value,
	}

	return result
}

func (this *ContainerGet[T]) AcceptAny(value any) (ok bool) {

	_, ok = value.(container.GetAny)
	return ok
}

func (this *ContainerGet[T]) Accept(container.GetAny) (ok bool) {

	return true
}

func (this *ContainerGet[T]) ConvertAny(value any) (any, bool, error) {

	cont, ok := value.(container.GetAny)
	if ok {
		return this.Convert(cont)
	}

	return nil, false, nil
}

func (this *ContainerGet[T]) Convert(value container.GetAny) (T, bool, error) {

	return ConvertAnyToTarget[T](*this.Value, value.GetAny())

}
