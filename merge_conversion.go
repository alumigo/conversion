package conversion

import "slices"

func MergeConversion(c1 []Conversion, c2 []Conversion) []Conversion {

	if len(c1) == 0 {
		return c2
	}
	if len(c2) == 0 {
		return c1
	}

	return slices.Concat(c1, c2)
}
