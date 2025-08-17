package conversion_type

import (
	"github.com/aeralia/conversion/conversion"
	"time"
)

func Http() []conversion.Convertible {

	parsers := []conversion.Convertible{}
	parsers = append(parsers,
		NewReflectionFromConversion[string](conversion.NewSlicesFirst[string](&parsers)),

		// boolean
		NewReflectionFromConversion[bool](conversion.NewBoolean()),
		NewReflectionFromConversion[bool](conversion.NewSlicesFirst[bool](&parsers)),

		// number
		NewReflectionFromConversion[int](conversion.NewNumberFromString[int]()),
		NewReflectionFromConversion[int](conversion.NewSlicesFirst[int](&parsers)),

		NewReflectionFromConversion[int8](conversion.NewNumberFromString[int8]()),
		NewReflectionFromConversion[int8](conversion.NewSlicesFirst[int8](&parsers)),

		NewReflectionFromConversion[int16](conversion.NewNumberFromString[int16]()),
		NewReflectionFromConversion[int16](conversion.NewSlicesFirst[int16](&parsers)),

		NewReflectionFromConversion[int32](conversion.NewNumberFromString[int32]()),
		NewReflectionFromConversion[int32](conversion.NewSlicesFirst[int32](&parsers)),

		NewReflectionFromConversion[int64](conversion.NewNumberFromString[int64]()),
		NewReflectionFromConversion[int64](conversion.NewSlicesFirst[int64](&parsers)),

		NewReflectionFromConversion[uint](conversion.NewNumberFromString[uint]()),
		NewReflectionFromConversion[uint](conversion.NewSlicesFirst[uint](&parsers)),

		NewReflectionFromConversion[uint8](conversion.NewNumberFromString[uint8]()),
		NewReflectionFromConversion[uint8](conversion.NewSlicesFirst[uint8](&parsers)),

		NewReflectionFromConversion[uint16](conversion.NewNumberFromString[uint16]()),
		NewReflectionFromConversion[uint16](conversion.NewSlicesFirst[uint16](&parsers)),

		NewReflectionFromConversion[uint32](conversion.NewNumberFromString[uint32]()),
		NewReflectionFromConversion[uint32](conversion.NewSlicesFirst[uint32](&parsers)),

		NewReflectionFromConversion[uint64](conversion.NewNumberFromString[uint64]()),
		NewReflectionFromConversion[uint64](conversion.NewSlicesFirst[uint64](&parsers)),

		NewReflectionFromConversion[float32](conversion.NewNumberFromString[float32]()),
		NewReflectionFromConversion[float32](conversion.NewSlicesFirst[float32](&parsers)),

		NewReflectionFromConversion[float64](conversion.NewNumberFromString[float64]()),
		NewReflectionFromConversion[float64](conversion.NewSlicesFirst[float64](&parsers)),

		// time
		NewReflectionFromConversion[time.Time](conversion.NewTimeFromString()),
		NewReflectionFromConversion[time.Time](conversion.NewSlicesFirst[time.Time](&parsers)),
	)

	return parsers
}
