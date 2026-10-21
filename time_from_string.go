package conversion

import (
	"time"
)

type TimeFromString struct {
	format []string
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

	result.ComposeConvertToType.Conversion = result
	result.ComposeIterableSelf.Conversion = result

	return result
}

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
