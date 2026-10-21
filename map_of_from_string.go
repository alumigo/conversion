package conversion

import errors "github.com/alumigo/errors"

type MapOfFromString[Key comparable, Value any] struct {
	MapFromString
	key   Conversion[string, Key]
	value Conversion[string, Value]
	ComposeConvertToType[string, map[Key]Value]

	//ComposeConvertTo[map[Key]Value]
}

func NewMapOfFromString[Key comparable, Value any](
	separator string,
	keyValue string,
	key Conversion[string, Key],
	value Conversion[string, Value],

) *MapOfFromString[Key, Value] {

	result := &MapOfFromString[Key, Value]{
		MapFromString: *NewMapFromString(separator, keyValue),
		key:           key,
		value:         value,
	}
	result.ComposeConvertToType.Conversion = result

	//result.ComposeConvertTo = ComposeConvertTo[map[Key]Value]{
	//	ComposeConversionPart: result,
	//}

	return result
}

func (this *MapOfFromString[Key, Value]) AcceptAny(value any) (ok bool) {
	_, ok = value.(string)
	return ok
}

//func (this *MapOfFromString[Key, Value]) ConvertAny(value any) (any, bool, error) {
//
//	return this.Convert(value)
//}

//func (this *MapOfFromString[Key, Value]) ConvertFromTo(value any) (result map[Key]Value, ok bool, err error) {
//
//	var strings map[string]string
//	strings, ok, err = this.MapFromString.ConvertTo(value)
//	if !ok || err != nil {
//		return result, false, err
//	}
//
//	result = make(map[Key]Value, len(strings))
//
//	//errs := make(errors.Errors, 0, len(strings))
//	errs := make(errors.Map, len(strings))
//
//	for key, val := range strings {
//
//		var keyConverted Key
//		var valueConverted Value
//
//		{
//			keyConverted, ok, err = this.key.ConvertTo(key)
//			if !ok {
//				continue
//			}
//			if err != nil {
//				//errs = append(errs, errors.NewKey(key, err))
//				errs[key] = errors.NewKey(key, err)
//				continue
//			}
//		}
//
//		{
//			valueConverted, ok, err = this.value.ConvertTo(val)
//			if !ok {
//				continue
//			}
//			if err != nil {
//				//errs = append(errs, errors.NewWithKey(key, err))
//				errs[key] = errors.NewValue(val, err)
//
//				continue
//			}
//		}
//
//		result[keyConverted] = valueConverted
//	}
//
//	if len(errs) > 0 {
//		return result, false, errs
//	}
//
//	return result, len(result) > 0, nil
//}

func (this *MapOfFromString[Key, Value]) Convert(value string) (result map[Key]Value, ok bool, err error) {

	var strings map[string]string
	strings, ok, err = this.MapFromString.Convert(value)
	if !ok || err != nil {
		return result, false, err
	}

	result = make(map[Key]Value, len(strings))

	//errs := make(errors.Errors, 0, len(strings))
	errs := make(errors.Map, len(strings))

	for key, val := range strings {

		var keyConverted Key
		var valueConverted Value

		{
			keyConverted, ok, err = this.key.Convert(key)
			if !ok {
				continue
			}
			if err != nil {
				//errs = append(errs, errors.NewKey(key, err))
				errs[key] = errors.NewKey(key, err)
				continue
			}
		}

		{
			valueConverted, ok, err = this.value.Convert(val)
			if !ok {
				continue
			}
			if err != nil {
				//errs = append(errs, errors.NewWithKey(key, err))
				errs[key] = errors.NewValue(val, err)

				continue
			}
		}

		result[keyConverted] = valueConverted
	}

	if len(errs) > 0 {
		return result, false, errs
	}

	return result, len(result) > 0, nil
}
