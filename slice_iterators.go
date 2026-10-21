package conversion

//import (
//	"iter"
//)
//
//func SliceIterators(
//	iterators ...func(any) (bool, int, iter.Seq2[int, any])) func(any) (bool, int, iter.Seq2[int, any],
//) {
//
//	return func(value any) (bool, int, iter.Seq2[int, any]) {
//
//		for _, iterator := range iterators {
//			ok, l, i := iterator(value)
//			if ok {
//				return ok, l, i
//			}
//		}
//
//		return false, 0, nil
//	}
//}
