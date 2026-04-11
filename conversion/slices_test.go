package conversion

import (
	errors2 "errors"
	"strconv"
	"testing"

	"github.com/aeralia/errors/errors"
	"github.com/stretchr/testify/assert"
)

func TestSlice(t *testing.T) {

	testCases := []struct {
		name       string
		conversion ConversionT[[]int]
		value      any
		expect     any
		expectOk   bool
		canConvert bool
		error      any
	}{
		{
			name:       "ints",
			conversion: NewSlices[[]int](NewNumberFromString[int](), SliceIteratorType[[]string]),
			value:      []int{1, 2, 3, 4, 5},
			expect:     []int{1, 2, 3, 4, 5},
			expectOk:   true,
			canConvert: true,
		},
		{
			name:       "int",
			conversion: NewSlices[[]int](NewNumberFromString[int](), SliceIteratorType[[]string]),
			value:      1,
			expect:     []int{1},
			expectOk:   true,
			canConvert: true,
		},
		{
			name:       "str of ints, no iterators",
			conversion: NewSlices[[]int](NewNumberFromString[int](), nil),
			value:      []string{"1", "2", "3", "4", "5"},
			expect:     []int(nil),
			expectOk:   false,
			canConvert: false,
		},
		{
			name:       "str of ints",
			conversion: NewSlices[[]int](NewNumberFromString[int](), SliceIteratorType[[]string]),
			value:      []string{"1", "2", "3", "4", "5"},
			expect:     []int{1, 2, 3, 4, 5},
			expectOk:   true,
			canConvert: true,
		},
		{
			name:       "str of ints, reflect []str",
			conversion: NewSlices[[]int](NewNumberFromString[int](), SliceIteratorReflect),
			value:      []string{"1", "2", "3", "4", "5"},
			expect:     []int{1, 2, 3, 4, 5},
			expectOk:   true,
			canConvert: true,
		},
		{
			name:       "str of ints, reflect [5]str",
			conversion: NewSlices[[]int](NewNumberFromString[int](), SliceIteratorReflect),
			value:      [5]string{"1", "2", "3", "4", "5"},
			expect:     []int{1, 2, 3, 4, 5},
			expectOk:   true,
			canConvert: true,
		},
		{
			name: "str of ints, multi iterator, []str",
			conversion: NewSlices[[]int](NewNumberFromString[int](), SliceIterators(
				SliceIteratorType[[]string],
				SliceIteratorReflect,
			)),
			value:      []string{"1", "2", "3", "4", "5"},
			expect:     []int{1, 2, 3, 4, 5},
			expectOk:   true,
			canConvert: true,
		},
		{
			name: "str of ints, multi iterator, [5]int",
			conversion: NewSlices[[]int](NewNumberFromString[int](), SliceIterators(
				SliceIteratorType[[]string],
				SliceIteratorReflect,
			)),
			value:      [5]int{1, 2, 3, 4, 5},
			expect:     []int{1, 2, 3, 4, 5},
			expectOk:   true,
			canConvert: true,
		},
		{
			name: "any of ints, multi iterator, [5]int",
			conversion: NewSlices[[]int](NewNumberFromString[int](), SliceIterators(
				SliceIteratorType[[]string],
				SliceIteratorReflect,
			)),
			value:      []any{1, 2, 3, 4, 5},
			expect:     []int{1, 2, 3, 4, 5},
			expectOk:   true,
			canConvert: true,
		},
		{
			name: "any of ints, 1 error, multi iterator, [5]int",
			conversion: NewSlices[[]int](NewNumberFromString[int](), SliceIterators(
				SliceIteratorType[[]string],
				SliceIteratorReflect,
			)),
			value:      []any{1, 2, "a", 4, 5},
			expect:     []int(nil),
			expectOk:   false,
			canConvert: true,
			error: errors.Map{
				2: &strconv.NumError{
					Func: "Atoi",
					Num:  "a",
					Err:  errors2.New("invalid syntax"),
				},
			},
		},
		{
			name: "any of ints, 1 error, multi iterator, [5]int",
			conversion: NewSlices[[]int](NewNumberFromString[int](), SliceIterators(
				SliceIteratorType[[]string],
				SliceIteratorReflect,
			)),
			value:      []any{1, 2, []string{}, 4, 5},
			expect:     []int(nil),
			expectOk:   false,
			canConvert: false,
			error:      nil,
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			assert.Equal(t, testCase.canConvert, testCase.conversion.CanConvert(testCase.value))
			converted, ok, err := testCase.conversion.ConvertT(testCase.value)
			assert.Equal(t, testCase.expectOk, ok)
			assert.Equal(t, testCase.expect, converted)
			assert.Equal(t, testCase.error, err)

		})
	}

}

func TestSliceTyped(t *testing.T) {

	type Ints []int
	type Strs []string

	testCases := []struct {
		name       string
		conversion ConversionT[Ints]
		value      any
		expect     any
		expectOk   bool
		canConvert bool
		error      any
	}{
		{
			name:       "[]int",
			conversion: NewSlices[Ints](NewNumberFromString[int](), SliceIteratorType[[]string]),
			value:      []int{1, 2, 3, 4, 5},
			expect:     Ints([]int{1, 2, 3, 4, 5}),
			expectOk:   true,
			canConvert: true,
		},
		{
			name:       "Ints",
			conversion: NewSlices[Ints](NewNumberFromString[int](), SliceIteratorType[[]string]),
			value:      Ints{1, 2, 3, 4, 5},
			expect:     Ints{1, 2, 3, 4, 5},
			expectOk:   true,
			canConvert: true,
		},
		{
			name:       "str of ints, no iterators",
			conversion: NewSlices[Ints](NewNumberFromString[int](), nil),
			value:      []string{"1", "2", "3", "4", "5"},
			expect:     Ints(nil),
			expectOk:   false,
			canConvert: false,
		},
		{
			name:       "[]str of ints",
			conversion: NewSlices[Ints](NewNumberFromString[int](), SliceIteratorType[[]string]),
			value:      []string{"1", "2", "3", "4", "5"},
			expect:     Ints{1, 2, 3, 4, 5},
			expectOk:   true,
			canConvert: true,
		},
		{
			name:       "Strs of ints",
			conversion: NewSlices[Ints](NewNumberFromString[int](), SliceIteratorType[Strs]),
			value:      Strs{"1", "2", "3", "4", "5"},
			expect:     Ints{1, 2, 3, 4, 5},
			expectOk:   true,
			canConvert: true,
		},
		{
			name:       "str of ints, reflect []str",
			conversion: NewSlices[Ints](NewNumberFromString[int](), SliceIteratorReflect),
			value:      []string{"1", "2", "3", "4", "5"},
			expect:     Ints{1, 2, 3, 4, 5},
			expectOk:   true,
			canConvert: true,
		},
		{
			name:       "str of ints, reflect [5]str",
			conversion: NewSlices[Ints](NewNumberFromString[int](), SliceIteratorReflect),
			value:      [5]string{"1", "2", "3", "4", "5"},
			expect:     Ints{1, 2, 3, 4, 5},
			expectOk:   true,
			canConvert: true,
		},
		{
			name: "str of ints, multi iterator, []str",
			conversion: NewSlices[Ints](NewNumberFromString[int](), SliceIterators(
				SliceIteratorType[[]string],
				SliceIteratorReflect,
			)),
			value:      []string{"1", "2", "3", "4", "5"},
			expect:     Ints{1, 2, 3, 4, 5},
			expectOk:   true,
			canConvert: true,
		},
		{
			name: "str of ints, multi iterator, [5]int",
			conversion: NewSlices[Ints](NewNumberFromString[int](), SliceIterators(
				SliceIteratorType[[]string],
				SliceIteratorReflect,
			)),
			value:      [5]int{1, 2, 3, 4, 5},
			expect:     Ints{1, 2, 3, 4, 5},
			expectOk:   true,
			canConvert: true,
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			assert.Equal(t, testCase.canConvert, testCase.conversion.CanConvert(testCase.value))
			converted, ok, err := testCase.conversion.ConvertT(testCase.value)
			assert.Equal(t, testCase.expectOk, ok)
			assert.Equal(t, testCase.expect, converted)
			assert.Equal(t, testCase.error, err)

		})
	}

}
