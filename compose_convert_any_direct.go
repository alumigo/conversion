package conversion

type ComposeConvertAnyDirect[To any] struct {
	Conversion interface {
		Convert(any) (To, bool, error)
	}
}

func (this ComposeConvertAnyDirect[To]) ConvertAny(value any) (any, bool, error) {

	return this.Conversion.Convert(value)
}
