package conversion

import (
	"time"
)

type StringFromTime struct {
	format string

	ComposeConvertToType[time.Time, string]
	ComposeIterableSelf[Conversion[time.Time, string]]
	ComposeAcceptType[time.Time]
	ComposeTargetType[string]
}

func NewStringFromTime(format string) *StringFromTime {

	result := &StringFromTime{
		format: format,
	}

	result.ComposeConvertToType.Conversion = result
	result.ComposeIterableSelf.Conversion = result

	return result
}

func NewStringFromTimeRFC3339() *StringFromTime {

	return NewStringFromTime(time.RFC3339)
}

func (n *StringFromTime) Convert(value time.Time) (result string, ok bool, err error) {

	return value.Format(n.format), true, nil

}
