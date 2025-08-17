package conversion

type CompositionConvertAny[Type any] struct {
	Converter interface {
		Convert(value any) (Type, bool, error)
	}
}

func (this CompositionConvertAny[Type]) ConvertAny(value any) (Type, bool, error) {

	return this.Converter.Convert(value)
}
