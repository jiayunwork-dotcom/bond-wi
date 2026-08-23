package input

import (
	"encoding/json"
	"fmt"
)

// MarshalJSON serialises a spec back to JSON. It is the inverse of Parse and
// is used by the report layer to echo the effective inputs of a run.
func MarshalJSON(s *Spec) ([]byte, error) {
	live := liveSpecAlias(s)
	return json.MarshalIndent(live, "", "  ")
}

// DefaultSpec returns a representative ball-mill spec, kept in sync with the
// shipped example file. Tests and documentation use it instead of repeating
// literal numbers.
func DefaultSpec() *Spec {
	return &Spec{
		Label:             "ore ball mill, typical mid-hardness ore",
		WorkIndexKwhPerSt: 11.5,
		Feed80Um:          2000,
		Product80Um:       75,
		GrainUnit:         "um",
		Basis:             "mass",
		DensityTPerM3:     2.65,
		MeasuredWKwhPerSt: 10.7,
	}
}

// EffectiveSummary describes the normalised inputs used by the kernel, so a
// report can state exactly what was computed even when the spec used mm.
func (s *Spec) EffectiveSummary() string {
	feed, product, err := s.Normalise()
	if err != nil {
		return fmt.Sprintf("spec %q: %v", s.Label, err)
	}
	gu, _ := ParseGrainUnit(s.GrainUnit)
	return fmt.Sprintf(
		"F=%.3f um, P=%.3f um (declared %g/%g %s), Wi=%.3f kWh/st, basis=%s",
		feed, product, s.Feed80Um, s.Product80Um, gu, s.WorkIndexKwhPerSt, s.Basis,
	)
}

// Fields returns the key/value pairs of a spec for table-style reporting.
func (s *Spec) Fields() [][2]string {
	feed, product, _ := s.Normalise()
	return [][2]string{
		{"label", s.Label},
		{"work_index_kwh_per_st", fmt.Sprint(s.WorkIndexKwhPerSt)},
		{"feed_80_um", fmt.Sprint(s.Feed80Um)},
		{"product_80_um", fmt.Sprint(s.Product80Um)},
		{"grain_unit", s.GrainUnit},
		{"basis", s.Basis},
		{"density_t_per_m3", fmt.Sprint(s.DensityTPerM3)},
		{"feed_um_normalised", fmt.Sprint(feed)},
		{"product_um_normalised", fmt.Sprint(product)},
	}
}
