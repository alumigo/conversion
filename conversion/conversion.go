package conversion

type ConverterFn[Data any] func() (Data, bool, error)

type Convertible interface {
	Convertible(any) bool

	// ConvertAny attempts to convert the given value to another type
	// The specific target type depends on the implementation.
	//
	// Parameters:
	//   - value: any value that needs to be converted
	//
	// Returns:
	//   - any: the converted value if successful, zero value otherwise
	//   - bool: true if value was convertible and conversion succeeded
	//           false if value type is not supported
	//   - error: if type is supported but conversion failed, nil on success
	//
	// Implementation note: concrete types should document their specific
	// conversion rules and supported target types.
	ConvertAny(value any) (any, bool, error)
}

type Conversion[Data any] interface {
	Convertible

	// Convert
	// Typed  version of Convertible.ConvertAny
	Convert(value any) (Data, bool, error)
}

type Containers interface {
	Convertibles() []Convertible
}
