package conversion

type ComposeIterableSelf[Target ConversionAny] struct {
	Conversion Target
}

func (this ComposeIterableSelf[Target]) IterateAny(fn func(ConversionAny) bool) {

	fn(this.Conversion)
}

func (this ComposeIterableSelf[Target]) Iterate(fn func(Target) bool) {

	fn(this.Conversion)
}
