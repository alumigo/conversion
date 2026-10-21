package conversion

func NewListAtAllPrimitive(conversions ConversionAny) []ConversionAny {

	return []ConversionAny{
		NewListAt[string](0, conversions),
		NewListAt[bool](0, conversions),
		NewListAt[int](0, conversions),
		NewListAt[int8](0, conversions),
		NewListAt[int16](0, conversions),
		NewListAt[int32](0, conversions),
		NewListAt[int64](0, conversions),
		NewListAt[uint](0, conversions),
		NewListAt[uint8](0, conversions),
		NewListAt[uint16](0, conversions),
		NewListAt[uint32](0, conversions),
		NewListAt[uint64](0, conversions),
		NewListAt[float32](0, conversions),
		NewListAt[float64](0, conversions),
	}

}
