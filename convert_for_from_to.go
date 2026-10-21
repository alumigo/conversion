package conversion

func ConvertFromAny[From any, To any](
	translator interface {
		Convert(From) (To, bool, error)
	},
	from any,
) (To, bool, error) {

	asserted, ok := from.(From)
	if ok {
		return translator.Convert(asserted)
	}

	//switch asserted := from.(type) {
	////case To:
	////	return asserted, true, nil
	//case From:
	//	return translator.Convert(asserted)
	//}

	var to To
	return to, false, nil
}
