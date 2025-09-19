package conversion

import (
	"errors"
	"time"

	errors2 "github.com/aeralia/errors/errors"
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

	switch value.(type) {
	case
		string,
		*string,
		time.Time,
		*time.Time:
		return true
	default:
		return false
	}
}

func (n *TimeFromString) Convert(value any) (_ time.Time, _ bool, _ error) {

	switch asserted := value.(type) {

	case string:

		if asserted == "" {
			return
		}

		for _, format := range n.format {

			t, err := time.Parse(format, asserted)
			if err == nil {
				return t, true, nil
			}
		}

		return time.Time{}, false, errors.New("invalid time format")

	case time.Time:

		return asserted, true, nil

	case *string:

		if asserted == nil {
			return
		}

		return n.Convert(*asserted)

	case *time.Time:

		if asserted == nil {
			return
		}

		return *asserted, true, nil

	default:
		return time.Time{}, false, errors2.NewTypeFromValue("", value, nil)
	}

}
