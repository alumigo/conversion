package conversion

type Slices[Value any] struct {
	*ConversionsT[Value]
	ComposeConversion[[]Value]
}

func NewSlices[Value any](
	parses *ConversionsT[Value],
) *Slices[Value] {

	result := &Slices[Value]{
		ConversionsT: parses,
	}
	result.ComposeConversion = ComposeConversion[[]Value]{
		ComposeConversionPart: result,
	}

	return result
}

func (n *Slices[Value]) CanConvert(value any) (ok bool) {

	switch value.(type) {
	case Value:
		return true

	case []Value:
		return true

	case []any:

		for _, v := range value.([]any) {

			if !n.ConversionsT.CanConvert(v) {
				return false
			}
			return true
		}
	}
	return false
}

//func (n *Slices[Value]) Convert(value any) (any, bool, error) {
//
//	return n.ConvertT(value)
//}

func (n *Slices[Value]) ConvertT(value any) (result []Value, ok bool, err error) {

	//result, ok = value.([]Value)
	//if ok {
	//	return result, true, nil
	//}

	//conversions := ConversionsT[Value](MergeConversionT(n.ConversionsT, ToConversionT[Value]))

	switch asserted := value.(type) {

	case []Value:
		return asserted, true, nil
	case Value:
		return []Value{asserted}, true, nil

	case []any:
		for _, val := range asserted {
			var item Value
			item, ok, err = n.ConversionsT.ConvertT(val)
			if !ok {
				return nil, false, err
			}
			result = append(result, item)
		}
		return result, true, err
	}

	return

}

//func Slices[Get any](value any) (result []Get, ok bool) {
//
//	switch asserted := value.(type) {
//
//	case []any:
//		for _, val := range asserted {
//			data, ok := n.conversions.ConvertT(val)
//			if !ok {
//				return nil, false
//			}
//			result = append(result, data)
//		}
//		return result, true
//	}
//
//	return
//
//}
