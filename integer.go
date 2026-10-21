package conversion

import (
	"github.com/alumigo/number"
)

func NewInteger[To number.Integer]() *Number[To] {

	return NewNumber[To]()

}
