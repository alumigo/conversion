package conversion

import (
	"time"
)

type StringFromTime struct {
	format string
	//ComposeConvertTo[string]
	ComposeConvertToType[time.Time, string]
	ComposeIterableSelf[Conversion[time.Time, string]]
	ComposeAcceptType[time.Time]
	ComposeTargetType[string]
}

func NewStringFromTime(format string) *StringFromTime {

	result := &StringFromTime{
		format: format,
	}
	//result.ComposeConvertTo = ComposeConvertTo[string]{
	//	ComposeConversionPart: result,
	//}
	result.ComposeConvertToType.Conversion = result
	result.ComposeIterableSelf.Conversion = result

	return result
}

func NewStringFromTimeRFC3339() *StringFromTime {
	return NewStringFromTime(time.RFC3339)
}

func (n *StringFromTime) AcceptAny(value any) bool {

	switch value.(type) {
	case time.Time, *time.Time:
		return true
	}
	return false
}

//func (n *StringFromTime) ConvertAny(value any) (result any, ok bool, err error) {
//
//	return n.Convert(value)
//}

func (n *StringFromTime) Convert(value time.Time) (result string, ok bool, err error) {

	return value.Format(n.format), true, nil

	//switch asserted := value.(type) {
	//case time.Time:
	//	return asserted.Format(n.format), true, nil
	//case *time.Time:
	//	return n.ConvertTo(*asserted)
	//}
	//
	//return result, false, errors.NewType(reflect.TypeOf(result), reflect.TypeOf(value))
}
