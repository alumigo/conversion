package conversion_type

import (
	"github.com/aeralia/conversion/conversion"
	"reflect"
)

type Reflection interface {
	conversion.Convertible
	Type() reflect.Type
	ConvertibleType(p reflect.Type) bool
	//ConvertUntyped(any) (any, bool, error)
}
