package conversion

//
//type ConversionsSubT[Type any] ConversionsT[Type]
//
//func (this ConversionsSubT[Type]) Conversions() []Conversion {
//
//	result := make([]Conversion, len(this))
//
//	for i := range this {
//		result[i] = Conversion(this[i])
//	}
//
//	return result
//
//}
//
//func (this ConversionsSubT[Type]) Convertible(value any) (ok bool) {
//
//	return ConversionsT[Type](this).Convertible(value, MergeConversion(this.Conversions()))
//
//}
//
//func (this ConversionsSubT[Value]) Convert(value any) (any, bool, error) {
//
//	return this.ConvertT(value)
//}
//
//func (this ConversionsSubT[Type]) ConvertT(value any) (result Type, ok bool, err error) {
//
//	return ConversionsT[Type](this).ConvertT(value, MergeConversion(this.Conversions()))
//
//}
