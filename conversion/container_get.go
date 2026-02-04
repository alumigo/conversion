package conversion

import "github.com/aeralia/value/container"

type ContainerGet[T any] struct {
	ComposeConversion[T]
	Value ConversionT[T]
}

func NewContainerGet[T any](value ConversionT[T]) *ContainerGet[T] {

	result := &ContainerGet[T]{
		Value: value,
	}

	result.ComposeConversion = ComposeConversion[T]{
		ComposeConversionPart: result,
	}

	return result
}

func (this *ContainerGet[T]) CanConvert(value any) (ok bool) {

	_, ok = value.(container.Get)
	return ok || this.Value.CanConvert(value)
}

//func (this *ContainerGet) Convert(value any) (any, bool, error) {
//
//	return this.ConvertT(value)
//}

func (this *ContainerGet[T]) ConvertT(value any) (T, bool, error) {

	cont, ok := value.(container.Get)
	if ok {
		return this.Value.ConvertT(cont.Get())
	}

	return this.Value.ConvertT(value)

}
