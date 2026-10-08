package conversion

import "github.com/alumigo/container"

// ContainerGet
// convert .Get() value from an interface container.Get
// or directly convert given value as fallback
type ContainerGet[T any] struct {
	ComposeConversion[T]
	Value ConversionT[T]
}

func NewContainerGet[T any](value ConversionT[T]) *ContainerGet[T] {

	result := &ContainerGet[T]{
		Value: value,
	}

	result.ComposeConversion.ComposeConversionPart = result

	return result
}

func (this *ContainerGet[T]) CanConvert(value any) (ok bool) {

	_, ok = value.(container.Get)
	return ok || this.Value.CanConvert(value)
}

func (this *ContainerGet[T]) ConvertT(value any) (T, bool, error) {

	cont, ok := value.(container.Get)
	if ok {
		return this.Value.ConvertT(cont.Get())
	}

	return this.Value.ConvertT(value)

}
