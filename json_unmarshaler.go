package conversion

import (
	"encoding/json"
)

type JsonUnmarshaler[Value json.Unmarshaler] struct {
	ComposeConversion[Value]
	JsonMarshal func(any) ([]byte, error)
	JsonToValue func() Value
}

func NewJsonUnmarshaler[Value json.Unmarshaler](
	jsonToValue func() Value,
	jsonMarshal func(any) ([]byte, error),
) *JsonUnmarshaler[Value] {

	result := &JsonUnmarshaler[Value]{
		JsonToValue: jsonToValue,
		JsonMarshal: jsonMarshal,
	}

	result.ComposeConversion = ComposeConversion[Value]{
		ComposeConversionPart: result,
	}

	return result
}

func (n *JsonUnmarshaler[Value]) CanConvert(value any) bool {

	//switch toValue.(type) {
	//case []byte, string:
	//default:
	//	return false
	//}
	return true
}

func (n *JsonUnmarshaler[Value]) ConvertT(value any) (result Value, _ bool, err error) {

	var data []byte
	data, err = n.JsonMarshal(value)
	if err != nil {
		return
	}

	result = n.JsonToValue()
	err = result.UnmarshalJSON(data)
	if err != nil {
		return result, false, err
	}
	return result, true, nil

}
