package conversion

import (
	"strings"
)

// MapFromString
// convert a delimited string into a map[string]string.
type MapFromString struct {
	separator string
	keyValue  string
	//ComposeConvertTo[map[string]string]
	ComposeConvertToType[string, map[string]string]
}

func NewMapFromString(separator string, keyValue string) *MapFromString {

	result := &MapFromString{
		separator: separator,
		keyValue:  keyValue,
	}

	//result.ComposeConvertTo = ComposeConvertTo[map[string]string]{
	//	ComposeConversionPart: result,
	//}
	result.ComposeConvertToType.Conversion = result

	return result
}

func (this *MapFromString) AcceptAny(value any) (ok bool) {
	_, ok = value.(string)
	return ok
}

//
//func (this *MapFromString) ConvertFromTo(value any) (map[string]string, bool, error) {
//
//	if !this.CanConvert(value) {
//		return nil, false, nil
//	}
//
//	str := value.(string)
//	if len(str) == 0 {
//		return nil, false, nil
//	}
//
//	data := make(map[string]string, 4)
//
//	for part := range strings.SplitSeq(str, this.separator) {
//
//		if len(part) == 0 {
//			continue
//		}
//
//		parts := strings.SplitN(part, this.keyValue, 2)
//		if len(parts) == 2 {
//			data[parts[0]] = parts[1]
//		} else {
//			data[parts[0]] = ""
//		}
//	}
//
//	return data, true, nil
//}

func (this *MapFromString) Convert(value string) (map[string]string, bool, error) {

	//if !this.CanConvert(value) {
	//	return nil, false, nil
	//}
	//
	//str := value.(string)
	if len(value) == 0 {
		return nil, false, nil
	}

	data := make(map[string]string, 4)

	for part := range strings.SplitSeq(value, this.separator) {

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
