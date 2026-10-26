package conversion

type StringApproximate[Value ~string] struct {
	ComposeConvertToType[string, Value]
	ComposeAcceptType[string]
	ComposeTargetType[Value]
	ComposeIterableSelf[Conversion[string, Value]]
}

func NewStringApproximate[Value ~string]() *StringApproximate[Value] {

	result := &StringApproximate[Value]{}

	result.ComposeConvertToType.Conversion = result
	result.ComposeIterableSelf.Conversion = result

	return result
}

func (n *StringApproximate[Value]) Parsable(value any) (ok bool) {

	_, ok = value.(Value)
	return ok
}

func (n *StringApproximate[Value]) Convert(value string) (result Value, ok bool, err error) {

	return Value(value), true, nil
}
