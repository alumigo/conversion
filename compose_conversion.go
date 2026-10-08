package conversion

type ComposeConversion[Type any] struct {
	ComposeConversionPart[Type]
}

func (this *ComposeConversion[Type]) Convert(value any) (any, bool, error) {

	return this.ComposeConversionPart.ConvertT(value)
}

func (this *ComposeConversion[Type]) ToTarget(value any) (target any, ok bool) {

	target, ok = value.(Type)
	return target, ok
}

func (this *ComposeConversion[Type]) Target() any {

	var result Type
	return result
}
