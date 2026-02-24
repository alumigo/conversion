package conversion

import (
	"strings"
)

type BooleanFromString struct {
	list map[string]bool
	ComposeConversion[bool]
}

func NewBooleanFromString() *BooleanFromString {

	return NewBooleanFromStringParameter([]string{"true", "1"}, []string{"false", "0"})
}

func NewBooleanFromStringParameter(true []string, false []string) *BooleanFromString {

	result := &BooleanFromString{
		list: make(map[string]bool, len(true)+len(false)),
	}
	//result.CanConvert()
	result.SetTrue(true)
	result.SetFalse(false)
	result.ComposeConversion = ComposeConversion[bool]{
		ComposeConversionPart: result,
	}
	return result
}

func (n *BooleanFromString) SetTrue(values []string) {
	n.Set(values, true)
}

func (n *BooleanFromString) SetFalse(values []string) {
	n.Set(values, false)
}

func (n *BooleanFromString) CanConvert(value any) bool {

	_, ok := value.(string)

	return ok
}

func (n *BooleanFromString) Set(values []string, bool bool) {

	for key := range n.list {
		if n.list[key] == bool {
			delete(n.list, key)
		}
	}

	for _, value := range values {
		n.list[strings.ToLower(value)] = bool
	}
}

//func (n *BooleanFromString) CanConvert(value any) (ok bool) {
//
//	_, ok = value.(string)
//	return ok
//}

//func (n *BooleanFromString) Convert(value any) (any, bool, error) {
//
//	return n.ConvertT(value)
//}

func (n *BooleanFromString) ConvertT(value any) (result bool, ok bool, err error) {

	var str string
	str, ok = value.(string)
	if !ok {
		return false, false, nil
	}

	if result, ok = n.ConvertString(str); ok {
		return result, true, nil
	}

	if result, ok = n.ConvertString(strings.ToLower(str)); ok {
		return result, true, nil
	}

	return false, false, nil
}

func (n *BooleanFromString) ConvertString(value string) (bool, bool) {

	if val, ok := n.list[value]; ok {
		return val, true
	}
	return false, false
}
