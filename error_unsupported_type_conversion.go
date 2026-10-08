package conversion

//import (
//	"fmt"
//
//	"github.com/alumigo/errors"
//
//	"reflect"
//)
//
//type ErrorUnsupportedTypeConversion struct {
//	*errors.Type
//}
//
//func NewErrorUnsupportedTypeConversion(
//	expected reflect.Type,
//	given reflect.Type,
//	previous error,
//) error {
//
//	return &ErrorUnsupportedTypeConversion{
//		Type: errors.NewType(expected, given, previous).(*errors.Type),
//	}
//}
//
//func (this *ErrorUnsupportedTypeConversion) Error() string {
//
//	return fmt.Sprintf("target type %s, given %s", this.Expected, this.Given)
//}
