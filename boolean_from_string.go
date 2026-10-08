package conversion

import (
	"strings"
)

// BooleanFromString
// convert string into boolean based on a configurable mapping.
type BooleanFromString struct {
	list map[string]bool
	ComposeConversion[bool]
	caseSensitive bool
}

func NewBooleanFromStringDefault() *BooleanFromString {

	return NewBooleanFromString(
		[]string{"true", "1", "yes"},
		[]string{"false", "0", "no"},
		false,
	)
}

func NewBooleanFromString(
	true []string,
	false []string,
	caseSensitive bool,
) *BooleanFromString {

	result := &BooleanFromString{
		list:          make(map[string]bool, len(true)+len(false)),
		caseSensitive: caseSensitive,
	}

	result.SetTrue(true)
	result.SetFalse(false)

	result.ComposeConversion.ComposeConversionPart = result

	return result
}

func (this *BooleanFromString) SetTrue(values []string) {

	this.Set(values, true)
}

func (this *BooleanFromString) SetFalse(values []string) {

	this.Set(values, false)
}

func (this *BooleanFromString) CanConvert(value any) bool {

	_, ok := value.(string)

	return ok
}

func (this *BooleanFromString) Set(values []string, bool bool) {

	for key := range this.list {
		if this.list[key] == bool {
			delete(this.list, key)
		}
	}

	for _, value := range values {
		this.list[strings.ToLower(value)] = bool
	}
}

func (this *BooleanFromString) ConvertT(value any) (result bool, ok bool, err error) {

	var str string
	str, ok = value.(string)
	if !ok {
		return false, false, nil
	}

	result, ok = this.ConvertString(str)
	if ok {
		return result, true, nil
	}

	if !this.caseSensitive {
		result, ok = this.ConvertString(strings.ToLower(str))
		if ok {
			return result, true, nil
		}
	}

	return false, false, nil
}

func (this *BooleanFromString) ConvertString(value string) (bool, bool) {

	if val, ok := this.list[value]; ok {
		return val, true
	}
	return false, false
}
