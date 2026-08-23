// Package input loads and normalises Bond work-index calculation specs.
//
// A spec is a JSON file that carries the material parameters for one
// comminution pass: the Bond work index Wi (kWh per short ton), the 80%
// passing feed size F and the 80% passing product size P. Sizes are read in
// micrometres by default and may also be given in millimetres; the package
// normalises everything to micrometres so the kernel never mixes units.
package input

import "fmt"

// Spec describes one offline comminution run. Field names follow the JSON
// keys used by example specs, so a file written by hand maps directly.
type Spec struct {
	// Label is a free-form description echoed in the report.
	Label string `json:"label"`

	// WorkIndexKwhPerSt is the Bond work index in kWh per short ton
	// (2000 lb). It must be positive.
	WorkIndexKwhPerSt float64 `json:"work_index_kwh_per_st"`

	// Feed80Um is the 80% passing size of the feed. The unit is micrometres
	// unless GrainUnit says otherwise.
	Feed80Um float64 `json:"feed_80_um"`

	// Product80Um is the 80% passing size of the product. It must be finer
	// than the feed (equal is allowed and means no reduction, W = 0).
	Product80Um float64 `json:"product_80_um"`

	// GrainUnit is "um" (default) or "mm". Sizes given in millimetres are
	// multiplied by 1000 during normalisation.
	GrainUnit string `json:"grain_unit,omitempty"`

	// DensityTPerM3 is the bulk density in tonnes per cubic metre. It is
	// only consulted when Basis is "volume".
	DensityTPerM3 float64 `json:"density_t_per_m3,omitempty"`

	// Basis selects the work basis: "mass" (default, kWh per tonne) or
	// "volume" (kWh per cubic metre, needs DensityTPerM3).
	Basis string `json:"basis,omitempty"`

	// InvertWi makes the CLI derive the work index from a measured specific
	// energy instead of using Wi directly.
	InvertWi bool `json:"invert_wi,omitempty"`

	// MeasuredWKwhPerSt is an optionally measured specific energy used by
	// the --invert flag to solve Wi backwards from the Bond equation.
	MeasuredWKwhPerSt float64 `json:"measured_w_kwh_per_st,omitempty"`

	// MeasuredWKwhPerM3 is an optionally measured volumetric specific energy
	// (kWh/m^3) used by `density --invert` to solve Wi from a density-scaled
	// measurement.
	MeasuredWKwhPerM3 float64 `json:"measured_w_kwh_per_m3,omitempty"`
}

// String renders a short human-readable tag for report titles.
func (s *Spec) String() string {
	if s.Label != "" {
		return s.Label
	}
	return fmt.Sprintf("F=%.0f um P=%.0f um Wi=%.2f kWh/st", s.Feed80Um, s.Product80Um, s.WorkIndexKwhPerSt)
}
