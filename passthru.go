package conversion

type Passthru[F any] struct {
	ComposeTargetType[F]
	ComposeConvertToType[F, F]
	ComposeAcceptType[F]
	ComposeIterableSelf[Conversion[F, F]]
}

func NewPassthru[F any]() *Passthru[F] {

	result := &Passthru[F]{}
	result.ComposeConvertToType.Conversion = result
	result.ComposeIterableSelf.Conversion = result
	return result
}

//func (n *Passthru[F]) Accept(F) (ok bool) {
//
//	return true
//}

func (n *Passthru[F]) Convert(value F) (res F, ok bool, _ error) {

	return value, true, nil

}
