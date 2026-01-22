package conversion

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
		if asserted == 0 {
			return false, true, nil
		}
		if asserted == 1 {
			return true, true, nil
		}
		return false, false, nil
	}

	return false, false, nil
}
