package conversion

type Assert[Result any] struct {
	ComposeConvertAnyDirect[Result]
	ComposeTargetType[Result]
	ComposeIterableSelf[Conversion[any, Result]]
}

func NewAssert[Result any]() *Assert[Result] {

	result := &Assert[Result]{}
	result.ComposeConvertAnyDirect.Conversion = result
	result.ComposeIterableSelf.Conversion = result
	return result
}

func (n *Assert[Result]) AcceptAny(value any) (ok bool) {

	return n.Accept(value)
}

func (n *Assert[Result]) Accept(value any) (ok bool) {

	_, ok = n.ToTarget(value)
	return
}

func (n *Assert[Result]) Convert(value any) (result Result, ok bool, err error) {

	result, ok = n.ToTarget(value)

	return result, ok, nil
}
