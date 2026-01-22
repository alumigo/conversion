package conversion

import (
	"reflect"
	"strconv"

	"github.com/aeralia/errors/errors"
)

type StringFromNumber struct {
	ComposeConversion[string]
}

func NewStringFromNumber() ConversionT[string] {

	result := &StringFromNumber{}
	result.ComposeConversion = ComposeConversion[string]{
		ComposeConversionPart: result,
	}
	return result
}

func (n *StringFromNumber) CanConvert(value any) bool {

	switch value.(type) {
	case string,
		int,
		int8,
		int16,
		int32,
		int64,
		uint,
		uint8,
		uint16,
		uint32,
		uint64,
		float64,
		float32:
		return true
	default:
		return false
	}
}

func (n *StringFromNumber) ConvertT(value any) (result string, ok bool, err error) {

	switch asserted := value.(type) {
	case string:
		return asserted, true, nil
	case int:
		return strconv.Itoa(asserted), true, nil
	case int8:
		return strconv.Itoa(int(asserted)), true, nil
	case int16:
		return strconv.Itoa(int(asserted)), true, nil
	case int32:
		return strconv.Itoa(int(asserted)), true, nil
	case int64:
		return strconv.FormatInt(asserted, 10), true, nil
	case uint:
		return strconv.FormatUint(uint64(asserted), 10), true, nil
	case uint8:
		return strconv.FormatUint(uint64(asserted), 10), true, nil
	case uint16:
		return strconv.FormatUint(uint64(asserted), 10), true, nil
	case uint32:
		return strconv.FormatUint(uint64(asserted), 10), true, nil
	case uint64:
		return strconv.FormatUint(asserted, 10), true, nil
	case float64:
		return strconv.FormatFloat(asserted, 'f', -1, 64), true, nil
	case float32:
		return strconv.FormatFloat(float64(asserted), 'f', -1, 64), true, nil
	}

	return result, false, errors.NewType(reflect.TypeOf(result), reflect.TypeOf(value), nil)
}
