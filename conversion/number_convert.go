package conversion

//import (
//	"github.com/aeralia/number/number"
//)
//
//type NumberConvert[Value number.Number] struct {
//	number Number[Value]
//	string NumberFromString[Value]
//}
//
//func (n *NumberConvert[Value]) Convertible(value any) (ok bool) {
//
//	return n.string.CanConvert(value) || n.number.CanConvert(value)
//}
//
//func (n *NumberConvert[Value]) Convert(value any) (result Value, ok bool, err error) {
//
//	result, ok, err = n.string.ConvertT(value)
//	if ok || err != nil {
//		return
//	}
//
//	result, ok, err = n.number.ConvertT(value)
//	if ok || err != nil {
//		return
//	}
//
//	return
//
//}
