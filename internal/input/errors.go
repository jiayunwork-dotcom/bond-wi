package input

import "fmt"

var ErrFeedNotPositive = fmt.Errorf("feed 80%% size F must be positive")

var ErrProductNotPositive = fmt.Errorf("product 80%% size P must be positive")

var ErrWorkIndexNotPositive = fmt.Errorf("work index Wi must be positive")

var ErrProductCoarser = fmt.Errorf("product 80%% size P must be finer than feed 80%% size F")

var ErrUnknownGrainUnit = fmt.Errorf("grain_unit must be \"um\" or \"mm\"")

var ErrUnknownBasis = fmt.Errorf("basis must be \"mass\" or \"volume\"")

var ErrDensityRequired = fmt.Errorf("basis \"volume\" requires density_t_per_m3 > 0")
