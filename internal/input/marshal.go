package input

import (
	"encoding/json"
	"fmt"
)

func MarshalJSON(s *Spec) ([]byte, error) {
	return json.MarshalIndent(s, "", "  ")
}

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
