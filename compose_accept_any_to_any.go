package conversion

type ComposeAcceptAnyToAny[To any] struct {
	Conversion interface {
		Accept(any) bool
	}
}

func (this ComposeAcceptAnyToAny[Type]) AcceptAny(value any) (ok bool) {

	return this.Conversion.Accept(value)
}
