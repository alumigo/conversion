package conversion

type Slices[Value any] struct {
	*Conversions[Value]
}

func NewSlices[Value any](
	parses *Conversions[Value],
) *Slices[Value] {

	return &Slices[Value]{
		Conversions: parses,
	}
}

func (n *Slices[Value]) IsConvertible(value any) (ok bool) {

	switch value.(type) {
	case Value:
		return true
	case []Value:
		return true
	}
	return false
}

func (n *Slices[Value]) Convert(value any) (result []Value, ok bool, err error) {

	switch asserted := value.(type) {

	case []any:
		for _, val := range asserted {
			var item Value
			item, ok, err = n.Conversions.Convert(val)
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
//			data, ok := n.Conversions.Convert(val)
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
