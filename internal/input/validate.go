package input

import "fmt"

// ValidateValues checks the three physical parameters after unit
// normalisation. It is the single gate every calculation path goes through,
// so the kernel itself can assume well-formed inputs.
//
// P == F is deliberately accepted: with no size reduction the Bond equation
// yields W = 0, which is the correct limit of the third theory. P > F
// (product coarser than feed) is rejected because the sqrt term would flip
// the sign of the specific energy.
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

// Validate runs normalisation and then the value gate on a parsed spec. It
// returns the normalised micrometre sizes along with the error, so callers
// can reuse the already-converted values instead of converting twice.
func (s *Spec) Validate() (feedUm, productUm float64, err error) {
	feedUm, productUm, err = s.Normalise()
	if err != nil {
		return 0, 0, err
	}
	if err := ValidateValues(s.WorkIndexKwhPerSt, feedUm, productUm); err != nil {
		return 0, 0, fmt.Errorf("%s: %w", s.Label, err)
	}
	return feedUm, productUm, nil
}

// ValidateWithChecks is the same gate as Validate but also verifies that the
// basis is legal and that a volume basis carries a density. The work
// subcommand uses it so every run is fully checked up front.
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
