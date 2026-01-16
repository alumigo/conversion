package conversion

type WrapToConversionParam[Type any] interface {
	ConvertT(any) (Type, bool, error)
	Convertible(any) bool
}

type WrapToConversion[Type any] struct {
	WrapToConversionParam[Type]
}

func NewWrapToConversion[Type any](
	wrapConvertAnyConverter WrapToConversionParam[Type],
) *WrapToConversion[Type] {

	return &WrapToConversion[Type]{
		WrapToConversionParam: wrapConvertAnyConverter,
	}
}

func (this WrapToConversion[Type]) Convert(value any) (any, bool, error) {

	return this.WrapToConversionParam.ConvertT(value)
}
