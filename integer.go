package conversion

import (
	"github.com/alumigo/number"
)

func NewInteger[Value number.Integer]() ConversionT[Value] {

	return NewNumber[Value]()

}
