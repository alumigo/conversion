package conversion

type BooleanFromNumber struct {
}

func NewBooleanFromNumber() *BooleanFromNumber {
	return &BooleanFromNumber{}
}

func (n *BooleanFromNumber) Convertible(value any) (ok bool) {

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

func (n *BooleanFromNumber) Convert(value any) (result bool, ok bool, err error) {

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
