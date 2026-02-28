package conversion

type Callback[Value any] struct {
	ComposeConversion[Value]
	canConvert func(value any) bool
	convert    func(value any) (Value, bool, error)
}

func NewCallback[Value any](
	canConvert func(value any) bool,
	convert func(value any) (Value, bool, error),

) *Callback[Value] {

	result := &Callback[Value]{
		canConvert: canConvert,
		convert:    convert,
	}

	result.ComposeConversion = ComposeConversion[Value]{
		ComposeConversionPart: result,
	}

	return result
}

func (n *Callback[Value]) CanConvert(value any) bool {

	return n.canConvert(value)
}

func (n *Callback[Value]) ConvertT(value any) (_ Value, _ bool, _ error) {

	return n.convert(value)
}
