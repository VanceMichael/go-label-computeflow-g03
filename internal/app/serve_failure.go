package app

func (a *App) returnServeFailure(err error) error {
	if closeErr := a.Store.Close(); closeErr != nil {
		return closeErr
	}
	return err
}
