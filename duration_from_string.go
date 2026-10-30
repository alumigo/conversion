package conversion

import (
	"time"

	"github.com/xhit/go-str2duration/v2"
)

type DurationFromString struct {
	ComposeConvertToType[string, time.Duration]
	ComposeTargetType[time.Duration]
	ComposeIterableSelf[Conversion[string, time.Duration]]
	ComposeAcceptType[string]
}

func NewDurationFromString() *DurationFromString {

	result := &DurationFromString{}

	result.ComposeConvertToType.Conversion = result
	result.ComposeIterableSelf.Conversion = result

	return result
}

func (n *DurationFromString) Convert(value string) (result time.Duration, ok bool, err error) {

	if value == "" {
		return
	}

	result, err = str2duration.ParseDuration(value)
	ok = err == nil

	return

}
