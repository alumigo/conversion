package conversion

import "github.com/aeralia/number/number"

type BooleanFromNumber struct {
	ComposeConversion[bool]
}

func NewBooleanFromNumber() ConversionT[bool] {

	result := &BooleanFromNumber{}
	result.ComposeConversion = ComposeConversion[bool]{
		ComposeConversionPart: result,
	}
	return result
}

func (n *BooleanFromNumber) CanConvert(value any) (ok bool) {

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
		uint64:
		return true
	default:
		return false
	}

}

func (n *BooleanFromNumber) ConvertT(value any) (result bool, ok bool, err error) {

	switch asserted := value.(type) {
	case int:
		return BooleanFromNumberConvertT[int](asserted)
	case int8:
		return BooleanFromNumberConvertT[int8](asserted)
	case int16:
		return BooleanFromNumberConvertT[int16](asserted)
	case int32:
		return BooleanFromNumberConvertT[int32](asserted)
	case int64:
		return BooleanFromNumberConvertT[int64](asserted)
	case uint:
		return BooleanFromNumberConvertT[uint](asserted)
	case uint8:
		return BooleanFromNumberConvertT[uint8](asserted)
	case uint16:
		return BooleanFromNumberConvertT[uint16](asserted)
	case uint32:
		return BooleanFromNumberConvertT[uint32](asserted)
	case uint64:
		return BooleanFromNumberConvertT[uint64](asserted)
	}

	return false, false, nil
}

func BooleanFromNumberConvertT[T number.Number](value T) (result bool, ok bool, err error) {

	switch value {
	case 1:
		return true, true, nil
	case 0:
		return false, true, nil
	default:
		return false, false, nil
	}
}
