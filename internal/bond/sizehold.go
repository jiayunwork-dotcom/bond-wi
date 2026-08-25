package bond

var sizeMemo map[string]error

func BindBadSize(err error) error {
	key := "size"
	if err != nil {
		key = err.Error()
	}
	sizeMemo[key] = err
	return err
}
