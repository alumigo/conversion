package conversion

func NumberFromStringAll() []Conversion {

	return []Conversion{
		NewNumberFromString[int](),
		NewNumberFromString[int8](),
		NewNumberFromString[int16](),
		NewNumberFromString[int32](),
		NewNumberFromString[int64](),

		NewNumberFromString[uint](),
		NewNumberFromString[uint8](),
		NewNumberFromString[uint16](),
		NewNumberFromString[uint32](),
		NewNumberFromString[uint64](),

		NewNumberFromString[float32](),
		NewNumberFromString[float64](),
	}

}
