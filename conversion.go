package conversion

//type ConverterFn[Data any] func() (Data, bool, error)

type SourceAny interface {
	AcceptAny(any) bool
}

type Source[Source any] interface {
	Accept(Source) bool
}

type TargetAny interface {

	// SourceCastAny
	// attempts to cast the input to the result type
	// returns the cast value and a success flag
	// used for filtering conversion by target type
	ToTargetAny(any) (any, bool)

	// ValueToAny
	// returns result type associated with the conversion instance.
	// used to identify supported target types for filtering by target type.
	ZeroTargetAny() any
}

type Target[Target any] interface {
	ToTarget(any) (Target, bool)
	ZeroTarget() Target
}

type ConversionAny interface {
	SourceAny
	TargetAny
	//IterateAny(func(ConversionAny) bool)

	// ConvertAny attempts to convert the given toValue to another type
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
	ConvertAny(value any) (any, bool, error)
}

type Conversion[S, T any] interface {
	Source[S]
	Target[T]
	//Iterate(func(Conversion[S, T]) bool)
	Convert(S) (T, bool, error)
	ConversionAny
}

type ListAny interface {
	ConversionAny
	AddAny(convertibles []ConversionAny)
	SetAny(convertibles []ConversionAny)
}

type List[S, T any] interface {
	ListAny
	Conversion[S, T]
	Add(convertibles []Conversion[S, T])
	Set(convertibles []Conversion[S, T])
}
