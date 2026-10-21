package conversion

//
//type ConversionsFromTo[F any, T any] []Conversion[F, T]
//
//func (this ConversionsFromTo[F, T]) ToTargetAny(val any) (any, bool) {
//
//	asserted, ok := val.(T)
//	return asserted, ok
//}
//
//func (this ConversionsFromTo[F, T]) ZeroTargetAny() any {
//
//	var t T
//	return t
//}
//
//func (this *ConversionsFromTo[F, T]) Add(convertibles []Conversion[F, T]) {
//
//	*this = append(*this, convertibles...)
//
//}
//
//func (this *ConversionsFromTo[F, T]) Set(convertibles []Conversion[F, T]) {
//
//	*this = convertibles
//
//	//new(Conversions[To[T]](this)).SetConversions(convertibles)
//}
//
//func (this ConversionsFromTo[F, T]) Convert(value F) (result T, ok bool, err error) {
//
//	if len(this) == 0 {
//		return
//	}
//
//	for _, parser := range this {
//
//		result, ok, err = parser.Convert(value)
//
//		if ok || err != nil {
//			return result, ok, err
//		}
//	}
//
//	return
//}
//
//func (this ConversionsFromTo[F, T]) ConvertAny(value F) (result T, ok bool, err error) {
//
//	if len(this) == 0 {
//		return
//	}
//
//	for _, parser := range this {
//
//		result, ok, err = parser.Convert(value)
//
//		if ok || err != nil {
//			return result, ok, err
//		}
//	}
//
//	return
//}
//
//func (this ConversionsFromTo[F, T]) Any() ConversionsAny {
//
//	results := make(ConversionsAny, len(this))
//
//	for i, parser := range this {
//
//		results[i] = parser
//	}
//
//	return results
//
//}
//
////func (this ConversionsFromTo[F, T]) ConvertFrom(value F) (any, bool, error) {
////
////	return ConvertForFromTo[any, F, T](this, value)
////}
////
////func (this ConversionsFromTo[F, T]) ConvertTo(value any) (T, bool, error) {
////
////	return ConvertForFromTo[any, F, T](this, value)
////}
////
////func (this ConversionsFromTo[F, T]) Convert(value any) (any, bool, error) {
////
////	return ConvertForFromTo[any, F, T](this, value)
////}
//
////func (this ConversionsFromTo[T]) AddConversionsz(convertibles []To[T]) {
////
////	a := len(this)
////	//any(this).(*Conversions[To[T]]).AddConversions(convertibles)
////}
