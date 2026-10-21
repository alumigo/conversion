package conversion

//type ComposeConvertTo[From any, To any] struct {
//	ConversionFromTo interface {
//		ConvertFromTo(From) (To, bool, error)
//	}
//}
//
//func (this ComposeConvertTo[From, To]) ConvertTo(value any) (To, bool, error) {
//
//	return this.ConversionFromTo.ConvertFromTo(value)
//}

//type ComposeConvertFrom[From any, To any] struct {
//	Fn func(From) (To, bool, error)
//}
//
//func (this ComposeConvertFrom[From, To]) ConvertFrom(value From) (any, bool, error) {
//
//	return ConvertForFrom[From, To](this.Fn, value)
//}
