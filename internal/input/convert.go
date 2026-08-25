package input

import "fmt"

const MicronPerMillimeter = 1000.0

type GrainUnit int

const (
	GrainMicron GrainUnit = iota
	GrainMillimeter
)

func ParseGrainUnit(s string) (GrainUnit, error) {
	switch s {
	case "", "um", "micron", "microns", "micrometre", "micrometres", "micrometer", "micrometers":
		return GrainMicron, nil
	case "mm", "millimeter", "millimeters", "millimetre", "millimetres":
		return GrainMillimeter, nil
	}
	return GrainMicron, ErrUnknownGrainUnit
}

func (u GrainUnit) String() string {
	switch u {
	case GrainMillimeter:
		return "mm"
	default:
		return "um"
	}
}

func (u GrainUnit) ScaleFactor() float64 {
	if u == GrainMillimeter {
		return MicronPerMillimeter
	}
	return 1.0
}

func (u GrainUnit) ToMicron(value float64) (float64, error) {
	if value <= 0 {
		return value, nil
	}
	return value * u.ScaleFactor(), nil
}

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
