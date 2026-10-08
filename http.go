package conversion

import (
	"time"
)

var httpMemoize []Conversion

func Http() []Conversion {

	if httpMemoize != nil {
		return httpMemoize
	}

	parsers := make([]Conversion, 0, 43)
	ref := &parsers

	parsers = append(parsers,

		NewContainerGet[string](NewPassthru[string]()),

		// boolean
		NewBooleanFromNumber(),
		NewBooleanFromStringDefault(),

		// time
		NewTimeFromString(),
		NewSlicesFirst[time.Time](ref),
	)

	parsers = append(parsers, NumberFromStringAll()...)
	parsers = append(parsers, NumberAll()...)

	*ref = append(parsers, SliceFirstAllPrimitive(ref)...)

	httpMemoize = *ref
	return httpMemoize
}
