package conversion

type ComposeAcceptAnyToAny struct {
	Conversion interface {
		Accept(any) bool
	}
}

func (this ComposeAcceptAnyToAny) AcceptAny(value any) (ok bool) {

	return this.Conversion.Accept(value)
}
