package handlers

func finishTx(work func() error, commit func() error, rollback func()) (err error) {
	committed := false

	defer func() {
		if r := recover(); r != nil {
			rollback()
			panic(r)
		}
		if !committed {
			rollback()
		}
	}()

	if err = work(); err != nil {
		return err
	}

	if err = commit(); err != nil {
		return err
	}

	committed = true
	return nil
}
