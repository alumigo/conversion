package conversion

type ComposeAcceptType[To any] struct {
}

func (this ComposeAcceptType[To]) Accept(to To) bool {

	return true
}

func (this ComposeAcceptType[To]) AcceptAny(to any) bool {

	_, ok := to.(To)
	if !ok {
		return false
	}

	return ok
}
