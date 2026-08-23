package bond

import "fmt"

// ErrInputsNotValid is returned by higher-level bond functions when the
// physical inputs fail the basic gate. Callers that already ran input
// validation should never see it.
var ErrInputsNotValid = fmt.Errorf("bond inputs not valid (Wi>0, 0<P<=F required)")

// ErrInversionDegenerate is returned when the kernel is zero (P == F) and a
// division by it is attempted.
var ErrInversionDegenerate = fmt.Errorf("inversion degenerate: kernel is zero when P == F")

// ErrDensityNotPositive is returned by the density path when bulk density is
// not positive.
var ErrDensityNotPositive = fmt.Errorf("density must be positive for volumetric conversion")
