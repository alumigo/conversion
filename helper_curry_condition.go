package conversion

//type HelperCurryConditionReturn[Return any] = func() (Return, bool, error)
//
//func HelperCurryCondition[Argument any, Return any](
//	build bool,
//	argument Argument,
//	condition func(Argument) (Return, bool, error),
//) func() (Return, bool, error) {
//
//	if !build {
//		return nil
//	}
//
//	return func() (Return, bool, error) {
//		return condition(argument)
//	}
//
//}
