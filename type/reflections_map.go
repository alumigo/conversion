package conversion_type

import (
	"reflect"
)

type ReflectionsMap map[reflect.Type]Reflections

func NewReflectionsMapFromList(
	reflections []Reflection,
) ReflectionsMap {

	reflectionsLength := len(reflections)
	maps := make(ReflectionsMap, reflectionsLength)

	for _, reflection := range reflections {

		types := reflection.Type()
		if _, ok := maps[types]; !ok {
			maps[types] = make(Reflections, 0, reflectionsLength)
		}

		maps[types] = append(maps[types], reflection)
	}

	return maps
}

//func (receiver ReflectionsMap) FilterType(rType reflect.reflectType) (refs Reflections, ok bool) {
//
//	refs, ok = receiver[rType]
//	return
//}

func (receiver ReflectionsMap) ConvertibleType(r reflect.Type) bool {

	if v, exists := receiver[r]; exists {
		return v.ConvertibleType(r)
	}

	return false
}

func (receiver ReflectionsMap) ConvertAny(t reflect.Type, value any) (any, bool, error) {

	parsers, exists := receiver[t]

	if exists {
		for _, parser := range parsers {

			result, ok, err := parser.ConvertAny(value)

			if ok || err != nil {
				return result, ok, err
			}
		}
	}

	return value, false, nil
}
