package conversion

func NumberAll() []Conversion {

	return []Conversion{
		NewNumber[int](),
		NewNumber[int8](),
		NewNumber[int16](),
		NewNumber[int32](),
		NewNumber[int64](),

		NewNumber[uint](),
		NewNumber[uint8](),
		NewNumber[uint16](),
		NewNumber[uint32](),
		NewNumber[uint64](),

		NewNumber[float32](),
		NewNumber[float64](),
	}

}
