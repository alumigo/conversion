package conversion

import (
	"errors"
	"time"
)

type TimeFromString struct {
	format []string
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
	return &TimeFromString{
		format: format,
	}
}

func (n *TimeFromString) ConvertAny(value any) (result any, ok bool, err error) {

	return n.Convert(value)
}

func (n *TimeFromString) Convertible(value any) (ok bool) {

	_, ok = value.(string)
	return ok
}

func (n *TimeFromString) Convert(value any) (time.Time, bool, error) {

	str, ok := value.(string)
	if !ok {
		return time.Time{}, false, nil
	}

	if str == "" {
		return time.Time{}, false, nil
	}

	for _, format := range n.format {

		t, err := time.Parse(format, str)
		if err == nil {
			return t, true, nil
		}
	}

	return time.Time{}, false, errors.New("invalid time format") // TODO IMPROVE MESSAGE

	//switch asserted := value.(type) {
	//case string:
	//	t, err := time.Parse(time.RFC3339, asserted)
	//	if err != nil {
	//		return time.Time{}, false, err
	//	}
	//	return t, true, nil
	//}
	//
	//return time.Time{}, false, nil
}
