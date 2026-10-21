package conversion

//type ComposeConversionParameter[Param any, Result any] struct {
//	ComposeParamTPart[Param, Result]
//}
//
//func (this *ComposeConversionParameter[Param, Result]) ConvertFrom(value Param) (any, error) {
//
//	return this.ComposeParamTPart.ConvertParamT(value)
//}

type ComposeConvertToType[From any, To any] struct {
	Conversion interface {
		Convert(From) (To, bool, error)
	}
}

//func (this ComposeConvertFromTo[From, To]) ConvertFrom(value Param) (any, bool, error) {
//
//	return ConvertForFromTo[From, To](this.ConversionFromTo, value)
//}
//
//func (this ComposeConvertFromTo[From, To]) ConvertTo(value any) (To, bool, error) {
//
//	return ConvertForFromTo[From, To](this.ConversionFromTo, value)
//}

func (this ComposeConvertToType[From, To]) ConvertAny(value any) (any, bool, error) {

	return ConvertFromAny[From, To](this.Conversion, value)
}
