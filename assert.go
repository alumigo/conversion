package conversion

type Assert[Result any] struct {
	ComposeConvertAnyDirect[Result]
	ComposeTargetType[Result]
	ComposeIterableSelf[Conversion[any, Result]]
	ComposeAcceptAnyToAny
}

func NewAssert[Result any]() *Assert[Result] {

	result := &Assert[Result]{}
	result.ComposeConvertAnyDirect.Conversion = result
	result.ComposeIterableSelf.Conversion = result
	result.ComposeAcceptAnyToAny.Conversion = result
	return result
}

func (this *Assert[Result]) Accept(value any) (ok bool) {

	_, ok = this.ToTarget(value)
	return
}

func (this *Assert[Result]) Convert(value any) (result Result, ok bool, err error) {

	result, ok = this.ToTarget(value)

	return result, ok, nil
}
