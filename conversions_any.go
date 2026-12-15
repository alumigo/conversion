package conversion

type ConversionsAny []ConversionAny

func (this *ConversionsAny) AddAny(convertibles ...ConversionAny) {

	*this = append(*this, convertibles...)
}

func (this *ConversionsAny) SetAny(convertibles ...ConversionAny) {

	*this = convertibles
}

func (this ConversionsAny) ConvertAny(value any) (any, bool, error) {

	return IterateConvertAny(this, value)
}

func (this ConversionsAny) ConvertAnyOrOriginal(value any) (any, error) {

	if len(this) == 0 {
		return value, nil
	}

	replace, ok, err := this.ConvertAny(value)
	if ok || err != nil {
		return replace, err
	}

	return value, nil
}
