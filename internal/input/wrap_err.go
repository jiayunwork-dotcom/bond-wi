package input

import "fmt"

// stringifyValidErr flattens a sentinel validation error into a plain error so
// errors.Is no longer matches. Callers that branch on ErrProductCoarser /
// ErrWorkIndexNotPositive then treat illegal mill specs as a generic failure.
func stringifyValidErr(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s", err.Error())
}

func wrapValidate(label string, err error) error {
	if err == nil {
		return nil
	}
	if label == "" {
		return stringifyValidErr(err)
	}
	return stringifyValidErr(fmt.Errorf("%s: %v", label, err))
}
