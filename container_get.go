package conversion

import "github.com/alumigo/container"

// ContainerGet
// convert .Get() value from an interface container.Get
// or directly convert given value as fallback
type ContainerGet[T any] struct {
	//ComposeConvertFromTo[any, container.Get, bool]
	ComposeTargetType[bool]

	ComposeIterableSelf[Conversion[container.Get, T]]
	//ComposeConvertTo[T]
	Value ConversionAny
}

func NewContainerGet[T any](
	value ConversionAny,
) *ContainerGet[T] {

	result := &ContainerGet[T]{
		Value: value,
	}

	return result
}

func (this *ContainerGet[T]) AcceptAny(value any) (ok bool) {

	_, ok = value.(container.Get)
	return ok
}

func (this *ContainerGet[T]) Accept(container.Get) (ok bool) {

	return true
}

func (this *ContainerGet[T]) ConvertAny(value any) (any, bool, error) {

	cont, ok := value.(container.Get)
	if ok {
		return this.Convert(cont)
	}

	return nil, false, nil
}

//func (this *ContainerGet[T]) ConvertFrom(value container.Get) (any, bool, error) {
//
//	return this.ConvertFromTo(value)
//
//}

func (this *ContainerGet[T]) Convert(value container.Get) (T, bool, error) {

	return ConvertAnyToTarget[T](this.Value, value.Get())

}
