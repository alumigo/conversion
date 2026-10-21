package conversion

//
//import (
//	"slices"
//)
//
//type ConversionsFromTo[F any, T any] []FromTo[F, T]
//
//func (this ConversionsFromTo[F, T]) IsTarget(value any) (ok bool) {
//
//	_, ok = value.(T)
//	return ok
//}
//
//func (this ConversionsFromTo[F, T]) Target() any {
//
//	var target F
//	return target
//}
//
//func (this *ConversionsFromTo[F, T]) AddConversions(convertibles []Any) {
//
//	filtered := FiltersT[F, T](convertibles, nil)
//	*this = slices.Clip(append(*this, filtered...))
//}
//
//func (this *ConversionsFromTo[F, T]) SetConversions(convertibles []Any) {
//
//	*this = FiltersT[F, T](convertibles, nil)
//
//}
//
//func (this ConversionsFromTo[F, T]) Any() []Any {
//
//	result := make([]Any, 0, len(this))
//
//	for _, item := range this {
//		result = append(result, item)
//	}
//
//	return result
//}
//
//func (this ConversionsFromTo[F, T]) To() []To[T] {
//
//	result := make([]To[T], 0, len(this))
//
//	for _, item := range this {
//		result = append(result, item)
//	}
//
//	return result
//}
//
//func (this ConversionsFromTo[F, T]) From() []From[F] {
//
//	result := make([]From[F], 0, len(this))
//
//	for _, item := range this {
//		result = append(result, item)
//	}
//
//	return result
//}
//
//func (this ConversionsFromTo[F, T]) CanConvert(value any) (ok bool) {
//
//	for _, parser := range this {
//		ok = parser.CanConvert(value)
//		if ok {
//			return
//		}
//	}
//
//	return
//}
//
//func (this ConversionsFromTo[F, T]) Convert(value any) (any, bool, error) {
//
//	return this.ConvertTo(value)
//}
//
//func (this ConversionsFromTo[F, T]) ConvertTo(value any) (any, bool, error) {
//
//	result, ok := value.(F)
//	if ok {
//		return this.ConvertFrom(result)
//	}
//
//	return nil, false, nil
//}
//
//func (this ConversionsFromTo[F, T]) ConvertFrom(value F) (any, bool, error) {
//
//	return this.ConvertFromTo(value)
//}
//
//func (this ConversionsFromTo[F, T]) ConvertFromTo(value F) (result T, ok bool, err error) {
//
//	for _, parser := range this {
//
//		if !parser.CanConvert(value) {
//			continue
//		}
//
//		result, ok, err = parser.ConvertFromTo(value)
//		if ok || err != nil {
//			return
//		}
//	}
//
//	return
//}
