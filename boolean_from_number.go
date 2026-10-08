package conversion

import "github.com/alumigo/number"

// BooleanFromNumber
// converts numeric inputs to boolean values
// 1 = true, otherwise = false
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

func (n *BooleanFromNumber) ConvertBoolean[T number.Number](value T) (result bool, ok bool, err error) {

	switch value {
	case 1:
		return true, true, nil
	case 0:
		return false, true, nil
	default:
		return false, false, nil
	}
}

func (n *BooleanFromNumber) ConvertT(value any) (result bool, ok bool, err error) {

	switch asserted := value.(type) {
	case int:
		return n.ConvertBoolean[int](asserted)
	case int8:
		return n.ConvertBoolean[int8](asserted)
	case int16:
		return n.ConvertBoolean[int16](asserted)
	case int32:
		return n.ConvertBoolean[int32](asserted)
	case int64:
		return n.ConvertBoolean[int64](asserted)
	case uint:
		return n.ConvertBoolean[uint](asserted)
	case uint8:
		return n.ConvertBoolean[uint8](asserted)
	case uint16:
		return n.ConvertBoolean[uint16](asserted)
	case uint32:
		return n.ConvertBoolean[uint32](asserted)
	case uint64:
		return n.ConvertBoolean[uint64](asserted)
	}

	return false, false, nil
}
