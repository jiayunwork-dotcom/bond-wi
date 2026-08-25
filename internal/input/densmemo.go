package input

var densMemo map[string]error

func bindBadDensity(err error) error {
	key := "density"
	if err != nil {
		key = err.Error()
	}
	densMemo[key] = err
	return err
}
