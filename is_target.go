package conversion

func IsTarget(conversion ConversionAny, value any) (ok bool) {

	_, ok = conversion.ToTargetAny(value)
	return
}
