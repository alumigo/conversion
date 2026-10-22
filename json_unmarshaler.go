package conversion

import (
	"encoding/json"
)

type JsonUnmarshaler[Value json.Unmarshaler] struct {
	Marshal   func(any) ([]byte, error)
	Unmarshal func() Value
	ComposeIterableSelf[Conversion[any, Value]]
	ComposeTargetType[Value]
}

func NewJsonUnmarshaler[Value json.Unmarshaler](
	unmarshal func() Value,
	marshal func(any) ([]byte, error),
) *JsonUnmarshaler[Value] {

	result := &JsonUnmarshaler[Value]{
		Unmarshal: unmarshal,
		Marshal:   marshal,
	}

	result.ComposeIterableSelf.Conversion = result

	return result
}

func (this *JsonUnmarshaler[Value]) Accept(any) bool {

	return true
}

func (this *JsonUnmarshaler[Value]) AcceptAny(any) bool {

	return true
}

func (this *JsonUnmarshaler[Value]) ConvertAny(value any) (any, bool, error) {

	return this.Convert(value)

}

func (this *JsonUnmarshaler[Value]) Convert(value any) (result Value, _ bool, err error) {

	var data []byte
	data, err = this.Marshal(value)
	if err != nil {
		return
	}

	result = this.Unmarshal()
	err = result.UnmarshalJSON(data)
	if err != nil {
		return result, false, err
	}
	return result, true, nil

}
