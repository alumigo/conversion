package conversion

type ConverterFn[Data any] func() (Data, bool, error)

type Conversion interface {
	CanConvert(any) bool

	// ToResult // TODO REMOVE IF POSSIBLE
	// converts the input to the target type
	// returns the converted value and a success flag
	// used for filtering conversion by target type
	ToResult(any) (any, bool)

	//TargetType() reflect.Type

	// Result // TODO REMOVE IF POSSIBLE
	// returns the specific target type associated with the conversion instance.
	// used to identify supported target types for conversion by target type.
	Result() any

	// Convert attempts to convert the given toValue to another type
	// The specific target type depends on the implementation.
	//
	// Parameters:
	//   - toValue: any toValue that needs to be converted
	//
	// Returns:
	//   - any: the converted toValue if successful, zero toValue otherwise
	//   - bool: true if toValue was convertible and conversion succeeded
	//           false if toValue type is not supported
	//   - error: if type is supported but conversion failed, nil on success
	//
	// Implementation note: concrete types should document their specific
	// conversion rules and supported target types.
	Convert(value any) (any, bool, error)
}

type ConversionT[Data any] interface {
	Conversion
	ComposeConversionPart[Data]
	// ConvertT
	// Typed  version of Conversion.ConvertAny
	//ConvertT(value any) (Data, bool, error)
}

//type Containers interface {
//	Convertibles() []Conversion
//}

type ComposeConversionPart[Type any] interface {
	//ConversionT[Type]
	ConvertT(any) (Type, bool, error)
	//CanConvert(any) bool
}
