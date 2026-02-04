package conversion_type

import (
	"time"

	"github.com/aeralia/conversion/conversion"
)

func Http() []conversion.Conversion {

	parsers := []conversion.Conversion{}
	parsers = append(parsers,
		conversion.NewSlicesFirst[string](&parsers),
		conversion.NewContainerGet[string](conversion.NewPassthru[string]()),

		// boolean
		conversion.NewBooleanFromNumber(),
		conversion.NewBooleanFromString(),
		conversion.NewSlicesFirst[bool](&parsers),

		// number
		conversion.NewNumberFromString[int](),
		conversion.NewNumber[int](),
		conversion.NewSlicesFirst[int](&parsers),

		conversion.NewNumberFromString[int8](),
		conversion.NewNumber[int8](),
		conversion.NewSlicesFirst[int8](&parsers),

		conversion.NewNumberFromString[int16](),
		conversion.NewNumber[int16](),
		conversion.NewSlicesFirst[int16](&parsers),

		conversion.NewNumberFromString[int32](),
		conversion.NewNumber[int32](),
		conversion.NewSlicesFirst[int32](&parsers),

		conversion.NewNumberFromString[int64](),
		conversion.NewNumber[int64](),
		conversion.NewSlicesFirst[int64](&parsers),

		conversion.NewNumberFromString[uint](),
		conversion.NewNumber[uint](),
		conversion.NewSlicesFirst[uint](&parsers),

		conversion.NewNumberFromString[uint8](),
		conversion.NewNumber[uint8](),
		conversion.NewSlicesFirst[uint8](&parsers),

		conversion.NewNumberFromString[uint16](),
		conversion.NewNumber[uint16](),
		conversion.NewSlicesFirst[uint16](&parsers),

		conversion.NewNumberFromString[uint32](),
		conversion.NewNumber[uint32](),
		conversion.NewSlicesFirst[uint32](&parsers),

		conversion.NewNumberFromString[uint64](),
		conversion.NewNumber[uint64](),
		conversion.NewSlicesFirst[uint64](&parsers),

		conversion.NewNumberFromString[float32](),
		conversion.NewNumber[float32](),
		conversion.NewSlicesFirst[float32](&parsers),

		conversion.NewNumberFromString[float64](),
		conversion.NewNumber[float64](),
		conversion.NewSlicesFirst[float64](&parsers),

		// time
		conversion.NewTimeFromString(),
		conversion.NewSlicesFirst[time.Time](&parsers),
	)

	return parsers
}
