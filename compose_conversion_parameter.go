package conversion

type ComposeConversionParameter[Param any, Result any] struct {
	ComposeParamTPart[Param, Result]
}

func (this *ComposeConversionParameter[Param, Result]) ConvertParam(value Param) (any, error) {

	return this.ComposeParamTPart.ConvertParamT(value)
}
