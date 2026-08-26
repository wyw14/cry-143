package launcher

func CombineLaunchResults(valveErr, routeErr error) error {
	if routeErr != nil {
		return routeErr
	}
	return nil
}
