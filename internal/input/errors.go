package input

import "fmt"

// ErrFeedNotPositive is returned when the 80% passing feed size is zero or
// negative. A zero feed size would make the sqrt factor 10/sqrt(0) diverge.
var ErrFeedNotPositive = fmt.Errorf("feed 80%% size F must be positive")

// ErrProductNotPositive is returned when the 80% passing product size is
// zero or negative.
var ErrProductNotPositive = fmt.Errorf("product 80%% size P must be positive")

// ErrWorkIndexNotPositive is returned when the work index Wi is zero or
// negative. The Bond third theory has no meaning for a non-positive Wi.
var ErrWorkIndexNotPositive = fmt.Errorf("work index Wi must be positive")

// ErrProductCoarser is returned when the product is coarser than the feed.
// Reducing P below F drives the sqrt term negative and would flip the sign
// of the specific energy; it is rejected rather than silently inverted.
var ErrProductCoarser = fmt.Errorf("product 80%% size P must be finer than feed 80%% size F")

// ErrUnknownGrainUnit is returned when GrainUnit is neither "um" nor "mm".
var ErrUnknownGrainUnit = fmt.Errorf("grain_unit must be \"um\" or \"mm\"")

// ErrUnknownBasis is returned when Basis is neither "mass" nor "volume".
var ErrUnknownBasis = fmt.Errorf("basis must be \"mass\" or \"volume\"")

// ErrDensityRequired is returned for a volume basis when the spec carries no
// bulk density, because kWh per cubic metre cannot be derived without it.
var ErrDensityRequired = fmt.Errorf("basis \"volume\" requires density_t_per_m3 > 0")
