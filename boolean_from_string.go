package conversion

import (
	"strings"
)

// BooleanFromString
// convert string into boolean based on a configurable mapping.
type BooleanFromString struct {
	ComposeTargetType[bool]
	ComposeIterableSelf[Conversion[string, bool]]
	ComposeAcceptType[string]

	original  map[string]bool
	lowerCase map[string]bool
}

func NewBooleanFromString(
	true []string,
	false []string,
	caseSensitive bool,
) *BooleanFromString {

	result := &BooleanFromString{
		original: make(map[string]bool, len(true)+len(false)),
	}

	result.SetTrue(true)
	result.SetFalse(false)
	result.SetCaseSensitive(caseSensitive)

	result.ComposeIterableSelf.Conversion = result

	return result
}

func NewBooleanFromStringDefault() *BooleanFromString {

	return NewBooleanFromString(
		[]string{"true", "1", "yes"},
		[]string{"false", "0", "no"},
		false,
	)
}

func (this *BooleanFromString) SetCaseSensitive(values bool) {

	if values {
		this.lowerCase = nil
		return
	}

	if this.lowerCase != nil {
		return
	}

	this.lowerCase = make(map[string]bool, len(this.original))

	for key, value := range this.original {

		this.lowerCase[strings.ToLower(key)] = value
	}

}

func (this *BooleanFromString) CaseSensitive() bool {

	return this.lowerCase != nil
}

func (this *BooleanFromString) SetTrue(values []string) {

	this.Set(values, true)
}

func (this *BooleanFromString) SetFalse(values []string) {

	this.Set(values, false)
}

func (this *BooleanFromString) Set(values []string, bool bool) {

	for _, key := range values {

		delete(this.original, key)

		if this.lowerCase != nil {
			delete(this.lowerCase, strings.ToLower(key))
		}
	}

	for _, value := range values {

		this.original[value] = bool

		if this.lowerCase != nil {
			this.original[strings.ToLower(value)] = bool
		}
	}
}

func (this *BooleanFromString) AcceptAny(value any) bool {

	switch value.(type) {
	case string:
		return true
	case bool:
		return true
	default:
		return false
	}
}

func (this *BooleanFromString) ConvertAny(value any) (any, bool, error) {

	switch asserted := value.(type) {
	case string:
		return this.Convert(asserted)
	case bool:
		return asserted, true, nil
	default:
		return false, false, nil
	}
}

func (this *BooleanFromString) Convert(value string) (result bool, ok bool, _ error) {

	if this.lowerCase != nil {
		result, ok = this.lowerCase[strings.ToLower(value)]
		return result, ok, nil
	}

	result, ok = this.original[value]
	return

}
