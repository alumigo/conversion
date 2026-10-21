package conversion

import (
	"strconv"
)

type StringFromInteger struct {
	//ComposeConvertTo[string]
	ComposeConvertToType[any, string]
	ComposeTargetType[string]
	ComposeIterableSelf[Conversion[any, string]]
}

func NewStringFromInteger() *StringFromInteger {

	result := &StringFromInteger{}
	//result.ComposeConvertTo = ComposeConvertTo[string]{
	//	ComposeConversionPart: result,
	//}
	result.ComposeConvertToType.Conversion = result
	result.ComposeIterableSelf.Conversion = result

	return result
}

func (this StringFromInteger) Accept(to any) bool {

	return this.AcceptAny(to)
}

func (this *StringFromInteger) AcceptAny(value any) bool {

	switch value.(type) {
	case int,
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

func (this *StringFromInteger) Convert(value any) (result string, ok bool, err error) {

	switch asserted := value.(type) {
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
	}

	return result, false, nil
}
