package conversion

//import (
//	"iter"
//	"reflect"
//)
//
//func SliceIteratorReflect(value any) (bool, int, iter.Seq2[int, any]) {
//
//	rv := reflect.ValueOf(value)
//
//	switch rv.Kind() {
//	case reflect.Slice, reflect.Array:
//
//		l := rv.Len()
//
//		return true, l, func(yield func(int, any) bool) {
//
//			for i := 0; i < l; i++ {
//				if !yield(i, rv.Index(i).Interface()) {
//					break
//				}
//			}
//		}
//
//	default:
//		return false, 0, nil
//	}
//
//}
