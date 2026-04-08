package conversion

import (
	"iter"
)

func SliceIterators(iterators ...func(any) (bool, iter.Seq2[int, any])) func(any) (bool, iter.Seq2[int, any]) {

	return func(value any) (bool, iter.Seq2[int, any]) {

		for _, iterator := range iterators {
			ok, i := iterator(value)
			if ok {
				return ok, i
			}
		}

		return false, nil
	}
}
