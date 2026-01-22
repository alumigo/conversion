package conversion

import (
	"reflect"
	"time"

	"github.com/aeralia/errors/errors"
)

type StringFromTime struct {
	format string
	ComposeConversion[string]
}

func NewStringFromTime(format string) *StringFromTime {

	result := &StringFromTime{
		format: format,
	}
	result.ComposeConversion = ComposeConversion[string]{
		ComposeConversionPart: result,
	}
	return result
}

func NewStringFromTimeRFC3339() *StringFromTime {
	return NewStringFromTime(time.RFC3339)
}

func (n *StringFromTime) CanConvert(value any) bool {

	switch value.(type) {
	case time.Time, *time.Time:
		return true
	}
	return false
}

func (n *StringFromTime) Convert(value any) (result any, ok bool, err error) {

	return n.ConvertT(value)
}

func (n *StringFromTime) ConvertT(value any) (result string, ok bool, err error) {

	switch asserted := value.(type) {
	case time.Time:
		return asserted.Format(n.format), true, nil
	case *time.Time:
		return n.ConvertT(*asserted)
	}

	return result, false, errors.NewType(reflect.TypeOf(result), reflect.TypeOf(value), nil)
}
