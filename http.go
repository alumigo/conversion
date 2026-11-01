package conversion

import (
	"mime/multipart"
	"time"
)

func Http() []ConversionAny {

	parsers := make(ConversionsAny, 0, 43)
	ref := &parsers

	parsers = append(parsers,
		// direct set
		NewAssert[string](),

		//NewContainerGet[string](NewPassthru[string]()),

		// boolean
		NewBooleanFromNumber(),
		NewBooleanFromStringDefault(),

		// time
		NewTimeFromString(),
		NewListAt[time.Time](0, ref),
		NewListAt[*multipart.FileHeader](0, ref),
	)

	parsers = append(parsers, NumberFromStringAll()...)
	parsers = append(parsers, NumberAll()...)

	parsers = append(parsers, ListAtAllPrimitive(ref)...)
	return parsers
}
