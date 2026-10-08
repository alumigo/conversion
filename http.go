package conversion

import (
	"time"
)

func Http() []Conversion {

	parsers := []Conversion{}
	parsers = append(parsers,
		NewSlicesFirst[string](&parsers),
		NewContainerGet[string](NewPassthru[string]()),

		// boolean
		NewBooleanFromNumber(),
		NewBooleanFromStringDefault(),
		NewSlicesFirst[bool](&parsers),

		// number
		NewNumberFromString[int](),
		NewNumber[int](),
		NewSlicesFirst[int](&parsers),

		NewNumberFromString[int8](),
		NewNumber[int8](),
		NewSlicesFirst[int8](&parsers),

		NewNumberFromString[int16](),
		NewNumber[int16](),
		NewSlicesFirst[int16](&parsers),

		NewNumberFromString[int32](),
		NewNumber[int32](),
		NewSlicesFirst[int32](&parsers),

		NewNumberFromString[int64](),
		NewNumber[int64](),
		NewSlicesFirst[int64](&parsers),

		NewNumberFromString[uint](),
		NewNumber[uint](),
		NewSlicesFirst[uint](&parsers),

		NewNumberFromString[uint8](),
		NewNumber[uint8](),
		NewSlicesFirst[uint8](&parsers),

		NewNumberFromString[uint16](),
		NewNumber[uint16](),
		NewSlicesFirst[uint16](&parsers),

		NewNumberFromString[uint32](),
		NewNumber[uint32](),
		NewSlicesFirst[uint32](&parsers),

		NewNumberFromString[uint64](),
		NewNumber[uint64](),
		NewSlicesFirst[uint64](&parsers),

		NewNumberFromString[float32](),
		NewNumber[float32](),
		NewSlicesFirst[float32](&parsers),

		NewNumberFromString[float64](),
		NewNumber[float64](),
		NewSlicesFirst[float64](&parsers),

		// time
		NewTimeFromString(),
		NewSlicesFirst[time.Time](&parsers),
	)

	return parsers
}
