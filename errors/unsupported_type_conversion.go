package errors

import (
	"fmt"
	"reflect"

	"github.com/aeralia/errors/errors"
)

type UnsupportedTypeConversion struct {
	*errors.Type
}

func NewUnsupportedTypeConversion(
	expected reflect.Type,
	given reflect.Type,
	previous error,
) error {

	return &UnsupportedTypeConversion{
		Type: errors.NewType(expected, given, previous).(*errors.Type),
	}
}

func (this *UnsupportedTypeConversion) Error() string {

	return fmt.Sprintf("target type %s, given %s", this.Expected, this.Given)
}
