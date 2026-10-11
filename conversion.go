package conversion

type ConverterFn[Data any] func() (Data, bool, error)

type Conversion interface {
	CanConvert(any) bool

	// ToResult
	// assert input to result type
	// returns the assert value and a success flag
	// used for filtering conversion by target type
	ToResult(any) (any, bool)

	//TargetType() reflect.Type

	// Result
	// returns result type associated with the conversion instance.
	// used to identify supported target types for filtering by target type.
	Result() any

	// Convert attempts to convert the given toValue to another type
	// The specific target type depends on the implementation.
	//
	// Parameters:
	//   - toValue: any toValue that needs to be converted
	//
	// Returns:
	//   - any: the converted value if successful, zero toValue otherwise
	//   - bool: true if type is supported and conversion succeeded
	//           false if type is not supported
	//   - error: if type is supported but conversion failed, nil on success
	//
	// Implementation note: concrete types should document their specific
	// conversion rules and supported target types.
	Convert(value any) (any, bool, error)
}

type ConversionT[Data any] interface {
	Conversion
	ComposeConversionPart[Data]
}

type ComposeConversionPart[Type any] interface {
	ConvertT(any) (Type, bool, error)
}

// ParameterT
// additional interface for conversion with typed Parameter and typed return
type ParameterT[Param any, Result any] interface {
	ComposeParamTPart[Param, Result]
	Parameter[Param]
}

// Parameter
// additional interface for conversion with typed Parameter
type Parameter[Parameter any] interface {
	Conversion
	ConvertParam(Parameter) (any, error)
}

type ComposeParamTPart[Param any, Result any] interface {
	ConversionT[Result]
	ConvertParamT(Param) (Result, error)
}
