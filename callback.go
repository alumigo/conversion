package conversion

type CallbackCanConvert = func(any) bool
type CallbackToTarget[Value any] = func(any) (Value, bool)
type CallbackConvert[Value any] = func(any, CallbackCanConvert) (Value, bool, error)

type Callback[Value any] struct {
	ComposeConversion[Value]
	canConvert CallbackCanConvert
	toTarget   CallbackToTarget[Value]
	convert    CallbackConvert[Value]
}

func NewCallback[Value any](
	canConvert CallbackCanConvert,
	toTarget CallbackToTarget[Value],
	convert CallbackConvert[Value],
) *Callback[Value] {

	result := &Callback[Value]{
		canConvert: canConvert,
		convert:    convert,
		toTarget:   toTarget,
	}

	result.ComposeConversion = ComposeConversion[Value]{
		ComposeConversionPart: result,
	}

	return result
}

func (n *Callback[Value]) ToResult(value any) (any, bool) {

	if n.toTarget != nil {
		result, ok := n.toTarget(value)
		if ok {
			return result, ok
		}
	}

	result, ok := n.ComposeConversion.ToResult(value)
	if ok {
		return result, ok
	}

	return nil, false
}

func (n *Callback[Value]) CanConvert(value any) bool {

	return n.canConvert(value)
}

func (n *Callback[Value]) ConvertT(value any) (Value, bool, error) {

	return n.convert(value, n.canConvert)
}
