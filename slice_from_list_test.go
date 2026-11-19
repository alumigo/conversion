package conversion

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestArrayToSliceCompatibility(t *testing.T) {

	var _ ConversionAny = NewSliceFromListBind[[]int](&[]ConversionAny{NewNumberFromString[int]()})
	var _ SourceAny = NewSliceFromListBind[[]int](&[]ConversionAny{NewNumberFromString[int]()})
	var _ Source[any] = NewSliceFromListBind[[]int](&[]ConversionAny{NewNumberFromString[int]()})
	var _ TargetAny = NewSliceFromListBind[[]int](&[]ConversionAny{NewNumberFromString[int]()})
	var _ Target[[]int] = NewSliceFromListBind[[]int](&[]ConversionAny{NewNumberFromString[int]()})
	var _ Conversion[any, []int] = NewSliceFromListBind[[]int](&[]ConversionAny{NewNumberFromString[int]()})
}

func TestArrayToSlice(t *testing.T) {

	testCases := []struct {
		name       string
		conversion Conversion[any, []int]
		value      any
		expect     any
		expectOk   bool
		canConvert bool
		error      any
	}{
		{
			name: "[]int to []int, same type",
			conversion: NewSliceFromListBind[[]int](
				&[]ConversionAny{
					NewWrapAnySource[int, int](NewPassthru[int]()),
				},
			),
			value:      []int{1, 2, 3, 4, 5},
			expect:     []int{1, 2, 3, 4, 5},
			expectOk:   true,
			canConvert: true,
		},
		{
			name: "[]string to []int",
			conversion: NewSliceFromListBind[[]int](
				&[]ConversionAny{
					NewNumberFromString[int](),
				},
			),
			value:      []string{"1", "2", "3", "4", "5"},
			expect:     []int{1, 2, 3, 4, 5},
			expectOk:   true,
			canConvert: true,
		},
		{
			name:       "[]int to []int, no conversion",
			conversion: NewSliceFromListBind[[]int](nil),
			value:      []int{1, 2, 3, 4, 5},
			expect:     []int{1, 2, 3, 4, 5},
			expectOk:   true,
			canConvert: true,
		},
		{
			name: "[]any to []int, mixed",
			conversion: NewSliceFromListBind[[]int](
				&[]ConversionAny{
					NewWrapAnySource[string, int](NewNumberFromString[int]()),
					NewWrapAnySource[int, int](NewPassthru[int]()),
				},
			),
			value:      []string{"1", "2", "3", "4", "5"},
			expect:     []int{1, 2, 3, 4, 5},
			expectOk:   true,
			canConvert: true,
		},
		{
			name: "[5]string to []int",
			conversion: NewSliceFromListBind[[]int](
				&[]ConversionAny{
					NewWrapAnySource[string, int](NewNumberFromString[int]()),
				},
			),
			value:      [5]string{"1", "2", "3", "4", "5"},
			expect:     []int{1, 2, 3, 4, 5},
			expectOk:   true,
			canConvert: true,
		},
		{
			name: "[5]int to []int",
			conversion: NewSliceFromListBind[[]int](
				&[]ConversionAny{
					NewWrapAnySource[int, int](NewPassthru[int]()),
				},
			),
			value:      [5]int{1, 2, 3, 4, 5},
			expect:     []int{1, 2, 3, 4, 5},
			expectOk:   true,
			canConvert: true,
		},
		{
			name: "[5]any to []int",
			conversion: NewSliceFromListBind[[]int](
				&[]ConversionAny{
					NewWrapAnySource[int, int](NewPassthru[int]()),
					NewWrapAnySource[string, int](NewNumberFromString[int]()),
				},
			),
			value:      [5]any{1, "2", 3, "4", 5},
			expect:     []int{1, 2, 3, 4, 5},
			expectOk:   true,
			canConvert: true,
		},
		{
			name: "1 to []int, fail",
			conversion: NewSliceFromListBind[[]int](
				&[]ConversionAny{
					NewWrapAnySource[int, int](NewPassthru[int]()),
					NewWrapAnySource[string, int](NewNumberFromString[int]()),
				},
			),
			value:      1,
			expect:     []int(nil),
			expectOk:   false,
			canConvert: false,
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			assert.Equal(t, testCase.canConvert, testCase.conversion.Accept(testCase.value))
			converted, ok, err := testCase.conversion.Convert(testCase.value)
			assert.Equal(t, testCase.expectOk, ok)
			assert.Equal(t, testCase.expect, converted)
			assert.Equal(t, testCase.error, err)

		})
	}

}

//func TestArrayToSliceTyped(t *testing.T) {
//
//	type Ints []int
//	type Strs []string
//
//	testCases := []struct {
//		name       string
//		conversion ToAny[Ints]
//		value      any
//		expect     any
//		expectOk   bool
//		canConvert bool
//		error      any
//	}{
//		{
//			name:       "identity: []int to Ints",
//			conversion: NewSlices[Ints](NewNumberFromString[int](), SliceIteratorType[[]string]),
//			value:      []int{1, 2, 3, 4, 5},
//			expect:     Ints([]int{1, 2, 3, 4, 5}),
//			expectOk:   true,
//			canConvert: true,
//		},
//		{
//			name:       "identity: Ints to Ints",
//			conversion: NewSlices[Ints](NewNumberFromString[int](), SliceIteratorType[[]string]),
//			value:      Ints{1, 2, 3, 4, 5},
//			expect:     Ints{1, 2, 3, 4, 5},
//			expectOk:   true,
//			canConvert: true,
//		},
//		{
//			name:       "[]string to Ints, no iterators (should fail)",
//			conversion: NewSlices[Ints](NewNumberFromString[int](), nil),
//			value:      []string{"1", "2", "3", "4", "5"},
//			expect:     Ints(nil),
//			expectOk:   false,
//			canConvert: false,
//		},
//		{
//			name:       "[]string to Ints using type iterator",
//			conversion: NewSlices[Ints](NewNumberFromString[int](), SliceIteratorType[[]string]),
//			value:      []string{"1", "2", "3", "4", "5"},
//			expect:     Ints{1, 2, 3, 4, 5},
//			expectOk:   true,
//			canConvert: true,
//		},
//		{
//			name:       "Strs to Ints using type iterator",
//			conversion: NewSlices[Ints](NewNumberFromString[int](), SliceIteratorType[Strs]),
//			value:      Strs{"1", "2", "3", "4", "5"},
//			expect:     Ints{1, 2, 3, 4, 5},
//			expectOk:   true,
//			canConvert: true,
//		},
//		{
//			name:       "[]string to Ints using reflect iterator",
//			conversion: NewSlices[Ints](NewNumberFromString[int](), SliceIteratorReflect),
//			value:      []string{"1", "2", "3", "4", "5"},
//			expect:     Ints{1, 2, 3, 4, 5},
//			expectOk:   true,
//			canConvert: true,
//		},
//		{
//			name:       "[5]string to Ints using reflect iterator",
//			conversion: NewSlices[Ints](NewNumberFromString[int](), SliceIteratorReflect),
//			value:      [5]string{"1", "2", "3", "4", "5"},
//			expect:     Ints{1, 2, 3, 4, 5},
//			expectOk:   true,
//			canConvert: true,
//		},
//		{
//			name: "[]string to Ints using multi iterator",
//			conversion: NewSlices[Ints](NewNumberFromString[int](), SliceIterators(
//				SliceIteratorType[[]string],
//				SliceIteratorReflect,
//			)),
//			value:      []string{"1", "2", "3", "4", "5"},
//			expect:     Ints{1, 2, 3, 4, 5},
//			expectOk:   true,
//			canConvert: true,
//		},
//		{
//			name: "[5]int to Ints using multi iterator",
//			conversion: NewSlices[Ints](NewNumberFromString[int](), SliceIterators(
//				SliceIteratorType[[]string],
//				SliceIteratorReflect,
//			)),
//			value:      [5]int{1, 2, 3, 4, 5},
//			expect:     Ints{1, 2, 3, 4, 5},
//			expectOk:   true,
//			canConvert: true,
//		},
//	}
//
//	for _, testCase := range testCases {
//
//		t.Run(testCase.name, func(t *testing.T) {
//
//			assert.Equal(t, testCase.canConvert, testCase.conversion.CanConvert(testCase.value))
//			converted, ok, err := testCase.conversion.ConvertTo(testCase.value)
//			assert.Equal(t, testCase.expectOk, ok)
//			assert.Equal(t, testCase.expect, converted)
//			assert.Equal(t, testCase.error, err)
//
//		})
//	}
//
//}
