package conversion

var jsonMemoize []Conversion

func Json() []Conversion {

	if jsonMemoize != nil {
		return jsonMemoize
	}

	jsonMemoize = []Conversion{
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

		// float
		NewNumber[float32](),
		NewNumber[float64](),

		// time
		NewTimeFromString(),
	}

	return jsonMemoize
}
