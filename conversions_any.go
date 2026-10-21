package conversion

//
//type ConversionsTo[T any] Conversions[To[T]]
//
//func (this ConversionsTo[Conversion]) ConvertX(value any) (any, bool, error) {
//
//	_ := Conversions[To[Conversion]](this)
//	//this.AddConversions()
//
//	if len(this) == 0 {
//		return value, false, nil
//	}
//
//	for _, parser := range this {
//
//		if !parser.CanConvert(value) {
//			continue
//		}
//
//		result, ok, err := parser.Convert(value)
//
//		if ok || err != nil {
//			return result, ok, err
//		}
//	}
//
//	return nil, false, nil
//}
//
//type ConversionsFrom[F any] Conversions[From[F]]
//type ConversionsFromTo[F any, T any] Conversions[FromTo[F, T]]

//type ConversionsAny []Any
//
//func (this *ConversionsAny) AddConversions(convertibles []Any) {
//
//	*this = append(*this, convertibles...)
//}

type ConversionsAny []ConversionAny

func (this ConversionsAny) ToTargetAny(val any) (any, bool) {

	return val, true
}

func (this ConversionsAny) ZeroTargetAny() any {

	return nil
}

func (this *ConversionsAny) AddAny(convertibles []ConversionAny) {

	*this = append(*this, convertibles...)
}

func (this *ConversionsAny) SetAny(convertibles []ConversionAny) {

	*this = convertibles
}

func (this ConversionsAny) AcceptAny(value any) bool {

	for _, convertible := range this {

		if convertible.AcceptAny(value) {
			return true
		}
	}

	return false
}

//
//func (this ConversionsAny) Filter[F ConversionAny](
//	fn func(ConversionAny) (F, bool),
//) []F {
//
//	results := make([]F, 0, len(this))
//
//	for _, value := range this {
//
//		asserted, ok := fn(value)
//		if ok {
//			results = append(results, asserted)
//			continue
//		}
//	}
//
//	return results
//}
//
//func (this ConversionsAny) FilterType[From any, Type any](
//	extraFilter func(ConversionAny) (Conversion[From, Type], bool),
//) []Conversion[From, Type] {
//
//	return this.Filter[Conversion[From, Type]](func(value ConversionAny) (Conversion[From, Type], bool) {
//
//		asserted, ok := any(value).(Conversion[From, Type])
//		if ok {
//			return asserted, ok
//		}
//
//		if extraFilter != nil {
//			asserted, ok = extraFilter(value)
//			return asserted, ok
//		}
//
//		return nil, false
//
//	})
//}

//
//func (this ConversionsAny) FilterFrom[F any](
//	extraFilter func(ConversionAny) (FromAny[F], bool),
//) []FromAny[F] {
//
//	return this.Filter(func(value ConversionAny) (FromAny[F], bool) {
//
//		asserted, ok := any(value).(FromAny[F])
//		if ok {
//			return asserted, ok
//		}
//
//		if extraFilter != nil {
//			asserted, ok = extraFilter(value)
//			return asserted, ok
//		}
//
//		return nil, false
//
//	})
//}
//
//func (this ConversionsAny) FilterTo[T any](
//	extraFilter func(ConversionAny) (ToAny[T], bool),
//) []ToAny[T] {
//
//	return this.Filter(func(value ConversionAny) (ToAny[T], bool) {
//
//		asserted, ok := any(value).(ToAny[T])
//		if ok {
//			return asserted, ok
//		}
//
//		if extraFilter != nil {
//			asserted, ok = extraFilter(value)
//			return asserted, ok
//		}
//
//		return nil, false
//	})
//}

func (this ConversionsAny) IterateAny(yield func(ConversionAny) bool) {

	for _, value := range this {

		for value2 := range value.IterateAny {

			if !yield(value2) {
				return
			}
		}
	}

}

func (this ConversionsAny) ConvertAny(value any) (any, bool, error) {

	return IterateConvertAny(this.IterateAny, value)

}
