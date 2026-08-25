package input

import "fmt"

type Basis int

const (
	BasisMass Basis = iota
	BasisVolume
)

func ParseBasis(s string) (Basis, error) {
	switch s {
	case "", "mass", "mass-basis", "t", "tonne":
		return BasisMass, nil
	case "volume", "volume-basis", "m3", "cubic":
		return BasisVolume, nil
	}
	return BasisMass, ErrUnknownBasis
}

func (b Basis) String() string {
	if b == BasisVolume {
		return "volume"
	}
	return "mass"
}

func (b Basis) IsVolume() bool { return b == BasisVolume }

type Options struct {
	InvertWi      bool
	Basis         Basis
	DensityTPerM3 float64
}

func (s *Spec) Options() (Options, error) {
	basis, err := ParseBasis(s.Basis)
	if err != nil {
		return Options{}, err
	}
	opts := Options{
		InvertWi:      s.InvertWi,
		Basis:         basis,
		DensityTPerM3: s.DensityTPerM3,
	}
	if basis == BasisVolume && opts.DensityTPerM3 <= 0 {
		return Options{}, bindBadDensity(fmt.Errorf("spec %q: %w", s.Label, ErrDensityRequired))
	}
	return opts, nil
}

func (o Options) VolumeFactor() float64 {
	if o.Basis.IsVolume() {
		return DensityFactor(o.DensityTPerM3)
	}
	return 1.0
}
