package conversion

//
//type Boolean struct {
//	number *BooleanFromNumber
//	string *BooleanFromString
//}
//
//func NewBoolean() *Boolean {
//	return &Boolean{
//		string: NewBooleanFromString(),
//		number: NewBooleanFromNumber(),
//	}
//}
//
//func NewBooleanParameter(true []string, false []string) *Boolean {
//	return &Boolean{
//		string: NewBooleanFromStringParameter(true, false),
//		number: NewBooleanFromNumber(),
//	}
//}
//
//func (n *Boolean) Convert(value any) (result any, ok bool, err error) {
//
//	return n.ConvertT(value)
//}
//
//func (n *Boolean) CanConvert(value any) bool {
//
//	return n.number.CanConvert(value) || n.string.CanConvert(value)
//}
//
//func (n *Boolean) ConvertT(value any) (result bool, ok bool, err error) {
//
//	if n.string.CanConvert(value) {
//
//		result, ok, err = n.string.Convert(value)
//		if ok || err != nil {
//			return
//		}
//	}
//
//	if n.number.CanConvert(value) {
//		result, ok, err = n.number.Convert(value)
//		if ok || err != nil {
//			return
//		}
//	}
//
//	return // TODO ADD ERROR
//
//}
