package conversion

import "reflect"

type ConverterFn[Data any] func() (Data, bool, error)

type Conversion interface {
	CanConvert(any) bool
	ToTarget(any) (any, bool)
	Target() any
	TargetType() reflect.Type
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
	Convert(value any) (any, bool, error)
}

type ConversionT[Data any] interface {
	Conversion

	// Convert
	// Typed  version of Conversion.ConvertAny
	ConvertT(value any) (Data, bool, error)
}

type Containers interface {
	Convertibles() []Conversion
}

type ComposeConversionPart[Type any] interface {
	ConvertT(any) (Type, bool, error)
	CanConvert(any) bool
}
