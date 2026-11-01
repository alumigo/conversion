package conversion

import (
	"strconv"
)

type StringFromFloat struct {
	ComposeConvertToType[any, string]
	ComposeTargetType[string]
	ComposeIterableSelf[Conversion[any, string]]
	ComposeAcceptAnyToAny
	precision int
}

func NewStringFromFloatAll() *StringFromFloat {

	return NewStringFromFloat(-1)
}

func NewStringFromFloat(
	precision int,
) *StringFromFloat {

	result := &StringFromFloat{
		precision: precision,
	}

	result.ComposeIterableSelf.Conversion = result
	result.ComposeConvertToType.Conversion = result
	result.ComposeAcceptAnyToAny.Conversion = result

	return result
}

func (n *StringFromFloat) Accept(value any) bool {

	switch value.(type) {
	case
		string,
		float64,
		float32:
		return true
	default:
		return false
	}
}

func (n *StringFromFloat) Convert(value any) (result string, ok bool, err error) {

	switch asserted := value.(type) {
	case string:
		return asserted, true, nil
	case float64:
		return strconv.FormatFloat(asserted, 'f', n.precision, 64), true, nil
	case float32:
		return strconv.FormatFloat(float64(asserted), 'f', n.precision, 64), true, nil
	}

	return
}
