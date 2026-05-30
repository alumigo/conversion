package conversion

import (
	"reflect"
	"strconv"

	"github.com/aeralia/errors/errors"
)

type StringFromFloat struct {
	ComposeConversion[string]
	precision int
}

func NewStringFromFloatAll() ConversionT[string] {

	return NewStringFromFloat(-1)
}

func NewStringFromFloat(
	precision int,
) ConversionT[string] {

	result := &StringFromFloat{
		precision: precision,
	}
	result.ComposeConversion = ComposeConversion[string]{
		ComposeConversionPart: result,
	}
	return result
}

func (n *StringFromFloat) CanConvert(value any) bool {

	switch value.(type) {
	case string,
		float64,
		float32:
		return true
	default:
		return false
	}
}

func (n *StringFromFloat) ConvertT(value any) (result string, ok bool, err error) {

	switch asserted := value.(type) {
	case string:
		return asserted, true, nil
	case float64:
		return strconv.FormatFloat(asserted, 'f', n.precision, 64), true, nil
	case float32:
		return strconv.FormatFloat(float64(asserted), 'f', n.precision, 64), true, nil
	}

	return result, false, errors.NewType(reflect.TypeOf(result), reflect.TypeOf(value), nil)
}
