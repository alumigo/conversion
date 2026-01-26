package conversion_type

import (
	"time"

	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/function/function"
)

func Json() []conversion.Conversion {

	return []conversion.Conversion{

		// integer
		NewReflectionFromConversion[int](conversion.NewInteger[int]()),
		NewReflectionFromConversion[int8](conversion.NewInteger[int8]()),
		NewReflectionFromConversion[int16](conversion.NewInteger[int16]()),
		NewReflectionFromConversion[int32](conversion.NewInteger[int32]()),
		NewReflectionFromConversion[int64](conversion.NewInteger[int64]()),
		NewReflectionFromConversion[uint](conversion.NewInteger[uint]()),
		NewReflectionFromConversion[uint8](conversion.NewInteger[uint8]()),
		NewReflectionFromConversion[uint16](conversion.NewInteger[uint16]()),
		NewReflectionFromConversion[uint32](conversion.NewInteger[uint32]()),
		NewReflectionFromConversion[uint64](conversion.NewInteger[uint64]()),
		NewReflectionFromConversion[*time.Time](conversion.NewJsonUnmarshaler[*time.Time](function.New[time.Time]())),

		// float
		NewReflectionFromConversion[float32](conversion.NewNumberFromString[float32]()),
		NewReflectionFromConversion[float64](conversion.NewNumberFromString[float64]()),

		// time
		NewReflectionFromConversion[time.Time](conversion.NewTimeFromString()),
	}
}
