package conversion

import (
	"time"
)

type TimeFromString struct {
	format []string
	//ComposeConvertTo[time.Time]
	ComposeConvertToType[string, time.Time]
	ComposeTargetType[time.Time]
	ComposeIterableSelf[Conversion[string, time.Time]]
	ComposeAcceptType[string]
}

func NewTimeFromString() *TimeFromString {

	return NewTimeFromStringParameter([]string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02",
	})
}

func NewTimeFromStringParameter(format []string) *TimeFromString {
	result := &TimeFromString{
		format: format,
	}
	//result.ComposeConvertTo = ComposeConvertTo[time.Time]{
	//	ComposeConversionPart: result,
	//}
	result.ComposeConvertToType.Conversion = result
	result.ComposeIterableSelf.Conversion = result

	return result
}

//func (n *TimeFromString) ConvertAny(value any) (result any, ok bool, err error) {
//
//	return n.ConvertTo(value)
//}

//func (n *TimeFromString) AcceptAny(value any) (ok bool) {
//
//	//switch value.(type) {
//	//case
//	//	string,
//	//	*string,
//	//	time.Time,
//	//	*time.Time:
//	//	return true
//	//default:
//	//	return false
//	//}
//}
//
//func (n *TimeFromString) Accept(value string) bool {
//
//	return true
//}
//
//func (n *TimeFromString) ConvertAny(value any) (_ any, _ bool, _ error) {
//
//	switch asserted := value.(type) {
//
//	case string:
//
//		return n.Convert(asserted)
//
//	case time.Time:
//
//		return asserted, true, nil
//
//	case *string:
//
//		if asserted == nil {
//			return
//		}
//
//		return n.Convert(*asserted)
//
//	case *time.Time:
//
//		if asserted == nil {
//			return
//		}
//
//		return *asserted, true, nil
//
//	default:
//		return time.Time{}, false, nil
//	}
//
//}

func (n *TimeFromString) Convert(value string) (result time.Time, ok bool, err error) {

	if value == "" {
		return
	}

	for _, format := range n.format {

		result, err = time.Parse(format, value)
		if err == nil {
			return result, true, nil
		}
	}

	return

}
