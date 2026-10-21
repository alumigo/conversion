package conversion

type ComposeTargetType[To any] struct {
}

func (this ComposeTargetType[To]) ToTarget(value any) (To, bool) {

	target, ok := value.(To)
	return target, ok
}

func (this ComposeTargetType[To]) ToTargetAny(value any) (any, bool) {

	return this.ToTarget(value)
}

func (this ComposeTargetType[To]) ZeroTarget() To {

	var result To
	return result
}

func (this ComposeTargetType[To]) ZeroTargetAny() any {

	return this.ZeroTarget()
}
