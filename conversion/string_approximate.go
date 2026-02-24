package conversion

type StringApproximate[Value ~string] struct {
	ComposeConversion[Value]
}

func NewStringApproximate[Value ~string]() *StringApproximate[Value] {

	result := &StringApproximate[Value]{}

	result.ComposeConversion = ComposeConversion[Value]{
		ComposeConversionPart: result,
	}

	return result
}

func (n *StringApproximate[Value]) Parsable(value any) (ok bool) {

	_, ok = value.(Value)
	return ok
}

func (n *StringApproximate[Value]) Convert(value any) (result Value, ok bool, err error) {

	str, ok := value.(string)
	if ok {
		return Value(str), true, nil
	}
	return result, ok, nil
}

//func StringApproximate[Get ~string](value any) (result Get, ok bool) {
//	var str string
//	str, ok = value.(string)
//	return Get(str), ok
//}
