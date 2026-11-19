package conversion

func ListAtAllPrimitiveBind(conversions *[]ConversionAny) []ConversionAny {

	return []ConversionAny{
		NewListAtBind[string](0, conversions),
		NewListAtBind[bool](0, conversions),
		NewListAtBind[int](0, conversions),
		NewListAtBind[int8](0, conversions),
		NewListAtBind[int16](0, conversions),
		NewListAtBind[int32](0, conversions),
		NewListAtBind[int64](0, conversions),
		NewListAtBind[uint](0, conversions),
		NewListAtBind[uint8](0, conversions),
		NewListAtBind[uint16](0, conversions),
		NewListAtBind[uint32](0, conversions),
		NewListAtBind[uint64](0, conversions),
		NewListAtBind[float32](0, conversions),
		NewListAtBind[float64](0, conversions),
	}

}
