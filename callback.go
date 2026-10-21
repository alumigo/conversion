package conversion

type CallbackCanConvert = func(any) bool
type CallbackToTarget[Value any] = func(any) (Value, bool)
type CallbackConvert[From any, Value any] = func(From, CallbackCanConvert) (Value, bool, error)

type Callback[From any, To any] struct {
	canConvert CallbackCanConvert
	toTarget   CallbackToTarget[To]
	convert    CallbackConvert[From, To]

	ComposeTargetType[To]
	ComposeConvertToType[From, To]
	ComposeIterableSelf[Conversion[From, To]]
}

func NewCallback[From any, To any](
	canConvert CallbackCanConvert,
	toTarget CallbackToTarget[To],
	convert CallbackConvert[From, To],
) *Callback[From, To] {

	result := &Callback[From, To]{
		canConvert: canConvert,
		convert:    convert,
		toTarget:   toTarget,
	}

	result.ComposeConvertToType.Conversion = result
	result.ComposeIterableSelf.Conversion = result

	return result
}

//func (n *Callback[From, To]) AssertTo(value any) (any, bool) {
//
//	if n.toTarget != nil {
//		result, ok := n.toTarget(value)
//		if ok {
//			return result, ok
//		}
//	}
//
//	result, ok := n.ComposeTo.AssertTo(value)
//	if ok {
//		return result, ok
//	}
//
//	return nil, false
//}

func (n *Callback[From, To]) AcceptAny(value any) bool {

	return n.canConvert(value)
}

func (n *Callback[From, To]) Accept(value From) bool {

	return n.canConvert(value)
}

func (n *Callback[From, To]) Convert(value From) (To, bool, error) {

	return n.convert(value, n.canConvert)
}
