package conversion_type

import (
	"reflect"

	"github.com/aeralia/conversion/conversion"
)

type Reflection interface {
	conversion.Conversion
	Type() reflect.Type
	ConvertibleType(p reflect.Type) bool
	//ConvertUntyped(any) (any, bool, error)
}
