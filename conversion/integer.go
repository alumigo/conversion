package conversion

import (
	"github.com/aeralia/number/number"
)

func NewInteger[Value number.Integer]() ConversionT[Value] {

	return NewNumber[Value]()

}
