package conversion

type WrapConvertAnyConverter[Type any] interface {
	Convert(value any) (Type, bool, error)
	Convertible(any) bool
}

type WrapConvertAny[Type any] struct {
	WrapConvertAnyConverter[Type]
}

func NewWrapConvertAny[Type any](
	wrapConvertAnyConverter WrapConvertAnyConverter[Type],
) *WrapConvertAny[Type] {

	return &WrapConvertAny[Type]{
		WrapConvertAnyConverter: wrapConvertAnyConverter,
	}
}

func (this WrapConvertAny[Type]) ConvertAny(value any) (any, bool, error) {

	return this.WrapConvertAnyConverter.Convert(value)
}
