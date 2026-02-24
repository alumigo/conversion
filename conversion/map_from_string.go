package conversion

import (
	"strings"
)

type MapFromString struct {
	separator string
	keyValue  string
	ComposeConversion[map[string]string]
}

func NewMapFromString(separator string, keyValue string) *MapFromString {

	result := &MapFromString{
		separator: separator,
		keyValue:  keyValue,
	}

	result.ComposeConversion = ComposeConversion[map[string]string]{
		ComposeConversionPart: result,
	}

	return result
}

func (this *MapFromString) CanConvert(value any) (ok bool) {
	_, ok = value.(string)
	return ok
}

//func (this *MapFromString) Convert(value any) (any, bool, error) {
//
//	return this.ConvertT(value)
//}

func (this *MapFromString) ConvertT(value any) (map[string]string, bool, error) {

	if !this.CanConvert(value) {
		return nil, false, nil
	}

	str := value.(string)
	if len(str) == 0 {
		return nil, false, nil
	}

	data := make(map[string]string, 4)

	for _, part := range strings.Split(str, this.separator) {

		if len(part) == 0 {
			continue
		}

		parts := strings.SplitN(part, this.keyValue, 2)
		if len(parts) == 2 {
			data[parts[0]] = parts[1]
		} else {
			data[parts[0]] = ""
		}
	}

	return data, true, nil
}
