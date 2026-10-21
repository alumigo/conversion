package conversion

type ComposeConvertToType[From any, To any] struct {
	Conversion interface {
		Convert(From) (To, bool, error)
	}
}

func (this ComposeConvertToType[From, To]) ConvertAny(value any) (any, bool, error) {

	return ConvertFromAny[From, To](this.Conversion, value)
}
