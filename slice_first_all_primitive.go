package conversion

func SliceFirstAllPrimitive(conversions *[]Conversion) []Conversion {

	return []Conversion{
		NewSlicesFirst[string](conversions),
		NewSlicesFirst[bool](conversions),
		NewSlicesFirst[int](conversions),
		NewSlicesFirst[int8](conversions),
		NewSlicesFirst[int16](conversions),
		NewSlicesFirst[int32](conversions),
		NewSlicesFirst[int64](conversions),
		NewSlicesFirst[uint](conversions),
		NewSlicesFirst[uint8](conversions),
		NewSlicesFirst[uint16](conversions),
		NewSlicesFirst[uint32](conversions),
		NewSlicesFirst[uint64](conversions),
		NewSlicesFirst[float32](conversions),
		NewSlicesFirst[float64](conversions),
	}

}
