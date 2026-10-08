package conversion

type Conversions []Conversion

//// TODO REMOVE IN FUTURE, USE PTR INSTEAD
//func (this *Conversions) Add(convertibles []Conversion) {
//
//	*this = append(*this, convertibles...)
//}
//
//// TODO REMOVE IN FUTURE, USE PTR INSTEAD
//func (this *Conversions) Set(convertibles []Conversion) {
//
//	*this = convertibles
//
//}

//func (this Conversions) Length() int {
//
//	return len(this)
//}

//func (this Conversions) IsTarget(value any) bool {
//
//	for _, convertible := range this {
//
//		if IsTarget(convertible, value) {
//			return true
//		}
//	}
//
//	return false
//}

func (this Conversions) CanConvert(value any) bool {

	for _, convertible := range this {

		if convertible.CanConvert(value) {
			return true
		}
	}

	return false
}

func (this Conversions) ConversionsT[Type any]() []ConversionT[Type] {

	conversions := make([]ConversionT[Type], 0, len(this))

	for _, convertible := range this {

		asserted, ok := convertible.(ConversionT[Type])
		if ok {
			conversions = append(conversions, asserted)
			continue
		}
	}

	return conversions
}

func (this Conversions) Convert(value any) (any, bool, error) {

	if len(this) == 0 {
		return value, false, nil
	}

	for _, parser := range this {

		if !parser.CanConvert(value) {
			continue
		}

		result, ok, err := parser.Convert(value)

		if ok || err != nil {
			return result, ok, err
		}
	}

	return nil, false, nil
}
