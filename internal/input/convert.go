package input

import "fmt"

// MicronPerMillimeter is the fixed conversion factor between the two grain
// size units the tool accepts. Reading a size in millimetres as micrometres
// silently divides sqrt(P) by sqrt(1000), which the tests are careful to
// catch.
const MicronPerMillimeter = 1000.0

// GrainUnit enumerates the accepted length units for 80% passing sizes.
type GrainUnit int

const (
	// GrainMicron is the default unit; the kernel works in micrometres.
	GrainMicron GrainUnit = iota
	// GrainMillimeter requires a x1000 scaling before entering the kernel.
	GrainMillimeter
)

// ParseGrainUnit maps a spec string ("um" or "mm") to the enumerated unit.
func ParseGrainUnit(s string) (GrainUnit, error) {
	switch s {
	case "", "um", "micron", "microns", "micrometre", "micrometres", "micrometer", "micrometers":
		return GrainMicron, nil
	case "mm", "millimeter", "millimeters", "millimetre", "millimetres":
		return GrainMillimeter, nil
	}
	return GrainMicron, ErrUnknownGrainUnit
}

// String renders the unit for labels and reports.
func (u GrainUnit) String() string {
	switch u {
	case GrainMillimeter:
		return "mm"
	default:
		return "um"
	}
}

// ScaleFactor returns how many micrometres one unit of u contains.
func (u GrainUnit) ScaleFactor() float64 {
	if u == GrainMillimeter {
		return MicronPerMillimeter
	}
	return 1.0
}

// ToMicron converts a size expressed in unit u to micrometres. A negative
// or zero value is left untouched and rejected later by validation, because
// silently mapping an invalid input into a valid-looking one would mask the
// error.
func (u GrainUnit) ToMicron(value float64) (float64, error) {
	if value <= 0 {
		return value, nil
	}
	return value * u.ScaleFactor(), nil
}

// Normalise resolves the spec's grain unit and returns feed/product sizes
// in micrometres, ready for the bond kernel.
func (s *Spec) Normalise() (feedUm, productUm float64, err error) {
	gu, err := ParseGrainUnit(s.GrainUnit)
	if err != nil {
		return 0, 0, fmt.Errorf("grain unit: %w", err)
	}
	feedUm, err = gu.ToMicron(s.Feed80Um)
	if err != nil {
		return 0, 0, fmt.Errorf("feed size: %w", err)
	}
	productUm, err = gu.ToMicron(s.Product80Um)
	if err != nil {
		return 0, 0, fmt.Errorf("product size: %w", err)
	}
	return feedUm, productUm, nil
}
