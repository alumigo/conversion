package conversion

import "reflect"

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
	resultz := *new(Type)
	_ = resultz
	rf := reflect.TypeOf(result)
	_ = rf
	return result
}

func (this *ComposeConversion[Type]) TargetType() reflect.Type {

	var result Type
	return reflect.TypeOf(&result).Elem()
}
