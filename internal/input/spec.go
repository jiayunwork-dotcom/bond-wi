package input

import "fmt"

type Spec struct {
	Label string `json:"label"`

	WorkIndexKwhPerSt float64 `json:"work_index_kwh_per_st"`

	Feed80Um float64 `json:"feed_80_um"`

	Product80Um float64 `json:"product_80_um"`

	GrainUnit string `json:"grain_unit,omitempty"`

	DensityTPerM3 float64 `json:"density_t_per_m3,omitempty"`

	Basis string `json:"basis,omitempty"`

	InvertWi bool `json:"invert_wi,omitempty"`

	MeasuredWKwhPerSt float64 `json:"measured_w_kwh_per_st,omitempty"`

	MeasuredWKwhPerM3 float64 `json:"measured_w_kwh_per_m3,omitempty"`
}

func (s *Spec) String() string {
	if s.Label != "" {
		return s.Label
	}
	return fmt.Sprintf("F=%.0f um P=%.0f um Wi=%.2f kWh/st", s.Feed80Um, s.Product80Um, s.WorkIndexKwhPerSt)
}
