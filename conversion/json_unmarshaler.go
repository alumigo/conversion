package conversion

import (
	"encoding/json"

	"github.com/bytedance/sonic"
)

type JsonUnmarshaler[Value json.Unmarshaler] struct {
	ComposeConversion[Value]
	factory func() Value
}

func NewJsonUnmarshaler[Value json.Unmarshaler](factory func() Value) *JsonUnmarshaler[Value] {

	result := &JsonUnmarshaler[Value]{
		factory: factory,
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
	data, err = sonic.ConfigFastest.Marshal(value)
	if err != nil {
		return
	}

	result = n.factory()
	err = result.UnmarshalJSON(data)
	if err != nil {
		return result, false, err
	}
	return result, true, nil

}
