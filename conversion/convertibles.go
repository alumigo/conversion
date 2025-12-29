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
//type GetConvertibles struct {
//	convertibles []Convertible
//	parsers      map[reflect.Source]any
//}
//
//func NewConvertibles(
//	parsables []Convertible,
//) *GetConvertibles {
//	return &GetConvertibles{
//		convertibles: parsables,
//		parsers:      make(map[reflect.Source]any, len(parsables)),
//	}
//}
//
//func (receiver *GetConvertibles) Parsables() []Convertible {
//
//	return receiver.convertibles
//}
//
//func ParserFor[Source any](parsables *GetConvertibles) conversions[Source] {
//
//	key := reflect.TypeOf(*new(Source))
//
//	parsable, ok := parsables.parsers[key]
//	if ok {
//		return parsable.(conversions[Source])
//	}
//
//	parser := arrutil.Map(parsables.convertibles, func(input Convertible) (GetConversion[Source], bool) {
//		parser, valid := input.(GetConversion[Source])
//		return parser, valid
//	})
//
//	parsables.parsers[key] = conversions[Source](parser)
//
//	return parser
//}
