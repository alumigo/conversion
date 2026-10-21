package conversion

import (
	"github.com/alumigo/errors"

	"reflect"
	"strconv"
)

type StringFromFloat struct {
	//ComposeConvertTo[string]
	ComposeConvertToType[any, string]
	ComposeTargetType[string]
	ComposeIterableSelf[Conversion[any, string]]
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
	//result.ComposeConvertTo = ComposeConvertTo[string]{
	//	ComposeConversionPart: result,
	//}
	result.ComposeIterableSelf.Conversion = result
	result.ComposeConvertToType.Conversion = result

	return result
}

func (n *StringFromFloat) AcceptAny(value any) bool {

	return n.Accept(value)
}
func (n *StringFromFloat) Accept(value any) bool {

	switch value.(type) {
	case
		float64,
		float32:
		return true
	default:
		return false
	}
}

func (n *StringFromFloat) Convert(value any) (result string, ok bool, err error) {

	switch asserted := value.(type) {
	case float64:
		return strconv.FormatFloat(asserted, 'f', n.precision, 64), true, nil
	case float32:
		return strconv.FormatFloat(float64(asserted), 'f', n.precision, 64), true, nil
	}

	return result, false, errors.NewType(reflect.TypeOf(result), reflect.TypeOf(value))
}
