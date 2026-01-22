package conversion

type ComposeConversion[Type any] struct {
	ComposeConversionPart[Type]
}

func (this *ComposeConversion[Type]) Convert(value any) (any, bool, error) {

	return this.ComposeConversionPart.ConvertT(value)
}

func (this *ComposeConversion[Type]) IsTarget(value any) (ok bool) {

	_, ok = value.(Type)
	return ok
}

func (this *ComposeConversion[Type]) Target() any {

	var result Type
	return result
}
