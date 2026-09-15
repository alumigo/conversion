package conversion

type Callback[Value any] struct {
	ComposeConversion[Value]
	canConvert func(value any) bool
	toTarget   func(value any) (any, bool)
	convert    func(value any) (Value, bool, error)
}

func NewCallback[Value any](
	canConvert func(value any) bool,
	isTarget func(value any) (any, bool),
	convert func(value any) (Value, bool, error),

) *Callback[Value] {

	result := &Callback[Value]{
		canConvert: canConvert,
		convert:    convert,
		toTarget:   isTarget,
	}

	result.ComposeConversion = ComposeConversion[Value]{
		ComposeConversionPart: result,
	}

	return result
}

func (n *Callback[Value]) ToTarget(value any) (any, bool) {

	if n.toTarget != nil {
		result, ok := n.toTarget(value)
		if ok {
			return result, ok
		}
	}

	result, ok := n.ComposeConversion.ToTarget(value)
	if ok {
		return result, ok
	}

	return nil, false
}

func (n *Callback[Value]) CanConvert(value any) bool {

	return n.canConvert(value)
}

func (n *Callback[Value]) ConvertT(value any) (_ Value, _ bool, _ error) {

	return n.convert(value)
}
