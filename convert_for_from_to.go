package conversion

func ConvertFromAny[From any, To any](
	converter interface {
		Convert(From) (To, bool, error)
	},
	from any,
) (To, bool, error) {

	switch asserted := from.(type) {
	case To:
		return asserted, true, nil
	case From:
		return converter.Convert(asserted)
	}

	var to To
	return to, false, nil
}
