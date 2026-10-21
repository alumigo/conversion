package conversion

//
//import (
//	"iter"
//)
//
//func SliceIteratorType[S ~[]Type, Type any](value any) (bool, int, iter.Seq2[int, any]) {
//
//	switch slice := value.(type) {
//	case []Type:
//		return true, len(slice), func(yield func(int, any) bool) {
//
//			for i, data := range slice {
//				if !yield(i, data) {
//					break
//				}
//			}
//		}
//	case S:
//		return true, len(slice), func(yield func(int, any) bool) {
//
//			for i, data := range slice {
//				if !yield(i, data) {
//					break
//				}
//			}
//		}
//
//	}
//
//	return false, 0, nil
//}
