package conversion

type ConversionsAny []ConversionAny

// //func (this ConversionsAny) ToTargetAny(val any) (any, bool) {
// //
// //	return val, true
// //}
// //
// //func (this ConversionsAny) ZeroTargetAny() any {
// //
// //	return nil
// //}
func (this *ConversionsAny) AddAny(convertibles ...ConversionAny) {

	*this = append(*this, convertibles...)
}

func (this *ConversionsAny) SetAny(convertibles ...ConversionAny) {

	*this = convertibles
}

// func (this ConversionsAny) AcceptAny(value any) bool {
//
//		for _, convertible := range this {
//
//			if convertible.AcceptAny(value) {
//				return true
//			}
//		}
//
//		return false
//	}
//
// //func (this ConversionsAny) IterateAny(yield func(ConversionAny) bool) {
// //
// //	for _, value := range this {
// //
// //		for value2 := range value.IterateAny {
// //
// //			if !yield(value2) {
// //				return
// //			}
// //		}
// //	}
// //
// //}
func (this ConversionsAny) ConvertAny(value any) (any, bool, error) {

	return IterateConvertAny(this, value)

}
