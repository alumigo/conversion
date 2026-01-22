package conversion

func Json() []Conversion {

	return []Conversion{

		// integer
		NewInteger[int](),
		NewInteger[int8](),
		NewInteger[int16](),
		NewInteger[int32](),
		NewInteger[int64](),
		NewInteger[uint](),
		NewInteger[uint8](),
		NewInteger[uint16](),
		NewInteger[uint32](),
		NewInteger[uint64](),
		//NewPointerDereference[time.Time](NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),

		// float
		NewNumber[float32](),
		NewNumber[float64](),

		// time
		NewTimeFromString(),
	}
}
