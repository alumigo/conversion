package conversion

type ComposeAcceptAnyToType[To any] struct {
	Conversion interface {
		Accept(To) bool
	}
}

func (this ComposeAcceptAnyToType[To]) AcceptAny(to any) bool {

	asserted, ok := to.(To)
	if !ok {
		return false
	}

	return this.Conversion.Accept(asserted)
}
