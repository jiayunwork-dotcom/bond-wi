package bond

import "fmt"

var ErrInputsNotValid = fmt.Errorf("bond inputs not valid (Wi>0, 0<P<=F required)")

var ErrInversionDegenerate = fmt.Errorf("inversion degenerate: kernel is zero when P == F")

var ErrDensityNotPositive = fmt.Errorf("density must be positive for volumetric conversion")
