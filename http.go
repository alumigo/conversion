package conversion

import (
	"mime/multipart"
	"time"
)

func Http() []ConversionAny {

	parsers := make([]ConversionAny, 0, 43)
	ref := &parsers

	parsers = append(parsers,
		// direct set
		NewAssert[string](),

		// boolean
		NewBooleanFromNumber(),
		NewBooleanFromStringDefault(),

		// time
		NewTimeFromStringDefault(),
		NewListAtBind[time.Time](0, ref),
		NewListAtBind[*multipart.FileHeader](0, ref),
	)

	parsers = append(parsers, NumberFromStringAll()...)
	parsers = append(parsers, NumberAll()...)

	parsers = append(parsers, ListAtAllPrimitiveBind(ref)...)
	return parsers
}
