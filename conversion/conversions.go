package conversion

type Conversions []Conversion

func (this Conversions) Convertible(value any) bool {

	for _, convertible := range this {

		if convertible.Convertible(value) {
			return true
		}
	}

	return false
}

func (this Conversions) Convert(value any) (any, bool, error) {

	for _, parser := range this {

		if !parser.Convertible(value) {
			continue
		}

		result, ok, err := parser.Convert(value)

		if ok || err != nil {
			return result, ok, err
		}
	}

	return nil, false, nil
}
