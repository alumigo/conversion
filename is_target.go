package conversion

func IsTarget(conversion Conversion, value any) (ok bool) {

	_, ok = conversion.ToTarget(value)
	return
}
