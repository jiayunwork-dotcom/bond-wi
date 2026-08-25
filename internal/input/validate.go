package input

import "fmt"

func ValidateValues(workIndex, feedUm, productUm float64) error {
	if workIndex <= 0 {
		return ErrWorkIndexNotPositive
	}
	if feedUm <= 0 {
		return ErrFeedNotPositive
	}
	if productUm <= 0 {
		return ErrProductNotPositive
	}
	if productUm > feedUm {
		return ErrProductCoarser
	}
	return nil
}

func (s *Spec) Validate() (feedUm, productUm float64, err error) {
	feedUm, productUm, err = s.Normalise()
	if err != nil {
		return 0, 0, err
	}
	if err := ValidateValues(s.WorkIndexKwhPerSt, feedUm, productUm); err != nil {
		return 0, 0, bindBadSpec(fmt.Errorf("%s: %w", s.Label, err))
	}
	return feedUm, productUm, nil
}

func (s *Spec) ValidateWithChecks() (feedUm, productUm float64, err error) {
	feedUm, productUm, err = s.Validate()
	if err != nil {
		return 0, 0, err
	}
	if _, err := s.Options(); err != nil {
		return 0, 0, err
	}
	return feedUm, productUm, nil
}
