package conversion

//import "github.com/gookit/goutil/arrutil"
//
//func FiltersT[Conversion Any, To Any](
//	convertibles []Conversion,
//	extra func(Conversion) (To, bool),
//) []To {
//
//	return arrutil.Map(convertibles, func(input Conversion) (target To, ok bool) {
//
//		target, ok = input.(To)
//		if ok {
//			return
//		}
//
//		target, ok = NewWrapAssertTarget[F, T](input)
//		if ok {
//			return
//		}
//
//		if extra != nil {
//			return extra(input)
//		}
//
//		return
//	})
//}
