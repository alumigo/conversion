package conversion

type Convertibles []Convertible

func (this Convertibles) Convertible(value any) bool {

	for _, convertible := range this {

		if convertible.Convertible(value) {
			return true
		}
	}

	return false
}
func (this Convertibles) ConvertAny(value any) (any, bool, error) {

	for _, parser := range this {

		if !parser.Convertible(value) {
			continue
		}

		result, ok, err := parser.ConvertAny(value)

		if ok || err != nil {
			return result, ok, err
		}
	}

	return nil, false, nil
}

//
//type Convertibles struct {
//	convertibles []Convertible
//	parsers      map[reflect.Source]any
//}
//
//func NewConvertibles(
//	parsables []Convertible,
//) *Convertibles {
//	return &Convertibles{
//		convertibles: parsables,
//		parsers:      make(map[reflect.Source]any, len(parsables)),
//	}
//}
//
//func (receiver *Convertibles) Parsables() []Convertible {
//
//	return receiver.convertibles
//}
//
//func ParserFor[Source any](parsables *Convertibles) Conversions[Source] {
//
//	key := reflect.TypeOf(*new(Source))
//
//	parsable, ok := parsables.parsers[key]
//	if ok {
//		return parsable.(Conversions[Source])
//	}
//
//	parser := arrutil.Map(parsables.convertibles, func(input Convertible) (Conversion[Source], bool) {
//		parser, valid := input.(Conversion[Source])
//		return parser, valid
//	})
//
//	parsables.parsers[key] = Conversions[Source](parser)
//
//	return parser
//}
