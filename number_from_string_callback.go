package conversion

import (
	"github.com/alumigo/number"
)

type NumberFromStringCallback[Number number.Number] struct {
	ComposeTargetType[Number]
	ComposeIterableSelf[Conversion[string, Number]]
	ComposeConvertToType[string, Number]
	ComposeAcceptType[string]

	callback func(string) (Number, error)
}

func NewNumberFromStringCallback[Number number.Number](
	callback func(string) (Number, error),
) *NumberFromStringCallback[Number] {

	this := &NumberFromStringCallback[Number]{
		callback: callback,
	}

	this.ComposeIterableSelf.Conversion = this
	this.ComposeConvertToType.Conversion = this

	return this
}

func (this *NumberFromStringCallback[Number]) Convert(value string) (result Number, ok bool, err error) {

	if len(value) == 0 {
		return
	}

	result, err = this.callback(value)
	return result, err == nil, err

}
