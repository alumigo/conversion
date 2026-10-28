package conversion

func ConvertFromAny[From any, To any](
	converter interface {
		Convert(From) (To, bool, error)
	},
	from any,
) (To, bool, error) {

	asserted, ok := from.(From)
	if ok {
		return converter.Convert(asserted)
	}

	var to To
	return to, false, nil
}
