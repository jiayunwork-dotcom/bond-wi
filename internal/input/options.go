package input

import "fmt"

// Basis selects whether the reported specific energy is per unit mass or per
// unit volume.
type Basis int

const (
	// BasisMass is the default: kWh per metric tonne (and kWh per short ton
	// as the headline alongside Wi).
	BasisMass Basis = iota
	// BasisVolume converts the energy to kWh per cubic metre using the bulk
	// density declared in the spec.
	BasisVolume
)

// ParseBasis maps the spec string to the enumerated basis. The empty string
// means mass.
func ParseBasis(s string) (Basis, error) {
	switch s {
	case "", "mass", "mass-basis", "t", "tonne":
		return BasisMass, nil
	case "volume", "volume-basis", "m3", "cubic":
		return BasisVolume, nil
	}
	return BasisMass, ErrUnknownBasis
}

// String renders the basis name for labels.
func (b Basis) String() string {
	if b == BasisVolume {
		return "volume"
	}
	return "mass"
}

// IsVolume reports whether the basis is volumetric.
func (b Basis) IsVolume() bool { return b == BasisVolume }

// Options bundles the run-time choices derived from a spec: whether to
// invert Wi, the energy basis and the bulk density.
type Options struct {
	// InvertWi asks the CLI to solve Wi from a measured specific energy.
	InvertWi bool
	// Basis is mass or volume.
	Basis Basis
	// DensityTPerM3 is the bulk density; only meaningful for a volume basis.
	DensityTPerM3 float64
}

// Options derives run-time options from a spec, applying defaults.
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
		return Options{}, fmt.Errorf("spec %q: %w", s.Label, ErrDensityRequired)
	}
	return opts, nil
}

// VolumeFactor returns the multiplier used to convert a mass-basis energy to
// the selected basis. A mass basis keeps the energy unchanged.
func (o Options) VolumeFactor() float64 {
	if o.Basis.IsVolume() {
		return DensityFactor(o.DensityTPerM3)
	}
	return 1.0
}
