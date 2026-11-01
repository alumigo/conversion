package conversion

import "github.com/alumigo/number"

// BooleanFromNumber
// converts numeric inputs to boolean values
// 1 = true, otherwise = false
type BooleanFromNumber struct {
	ComposeConvertAnyDirect[bool]
	ComposeTargetType[bool]
	ComposeIterableSelf[Conversion[any, bool]]
	ComposeAcceptAnyToAny
}

func NewBooleanFromNumber() *BooleanFromNumber {

	result := &BooleanFromNumber{}
	result.ComposeConvertAnyDirect.Conversion = result
	result.ComposeIterableSelf.Conversion = result
	result.ComposeAcceptAnyToAny.Conversion = result
	return result
}

func (n *BooleanFromNumber) Accept(value any) (ok bool) {

	switch value.(type) {
	case bool,
		int,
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

func (n *BooleanFromNumber) ConvertNumber[T number.Number](value T) (result bool, ok bool, err error) {

	switch value {
	case 1:
		return true, true, nil
	case 0:
		return false, true, nil
	default:
		return false, false, nil
	}
}

func (n *BooleanFromNumber) Convert(value any) (result bool, ok bool, err error) {

	switch asserted := value.(type) {
	case bool:
		return asserted, true, nil
	case int:
		return n.ConvertNumber[int](asserted)
	case int8:
		return n.ConvertNumber[int8](asserted)
	case int16:
		return n.ConvertNumber[int16](asserted)
	case int32:
		return n.ConvertNumber[int32](asserted)
	case int64:
		return n.ConvertNumber[int64](asserted)
	case uint:
		return n.ConvertNumber[uint](asserted)
	case uint8:
		return n.ConvertNumber[uint8](asserted)
	case uint16:
		return n.ConvertNumber[uint16](asserted)
	case uint32:
		return n.ConvertNumber[uint32](asserted)
	case uint64:
		return n.ConvertNumber[uint64](asserted)
	}

	return false, false, nil
}
