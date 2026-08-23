package report

import (
	"encoding/json"
	"fmt"
)

// WorkJSON is the machine-readable form of a work report. It mirrors the
// fields of WorkReport but keeps the raw floats, so a script can re-use the
// numbers without parsing the human table.
type WorkJSON struct {
	Tool       string  `json:"tool"`
	Command    string  `json:"command"`
	Label      string  `json:"label"`
	WorkIndex  float64 `json:"work_index_kwh_per_st"`
	FeedUm     float64 `json:"feed_um"`
	ProductUm  float64 `json:"product_um"`
	Kernel     float64 `json:"kernel"`
	Reduction  float64 `json:"reduction_ratio"`
	Basis      string  `json:"basis"`
	W          float64 `json:"w_kwh_per_st"`
	WTonne     float64 `json:"w_kwh_per_tonne"`
	WM3        float64 `json:"w_kwh_per_m3,omitempty"`
	InvertedWi float64 `json:"inverted_wi,omitempty"`
}

// RenderWorkJSON serialises a WorkReport as indented JSON.
func RenderWorkJSON(r WorkReport) string {
	wt := r.SpecificEnergyKwhPerSt * 1.102311310924388
	wm3 := 0.0
	basis := "mass"
	if r.VolumeFactor > 1 {
		basis = "volume"
		wm3 = r.SpecificEnergyKwhPerSt * r.VolumeFactor
	}
	payload := WorkJSON{
		Tool:      "bond-wi",
		Command:   "work",
		Label:     r.Label,
		WorkIndex: r.WorkIndexKwhPerSt,
		FeedUm:    r.FeedUm,
		ProductUm: r.ProductUm,
		Kernel:    r.Kernel,
		Reduction: r.ReductionRatio,
		Basis:     basis,
		W:         r.SpecificEnergyKwhPerSt,
		WTonne:    wt,
		WM3:       wm3,
	}
	out, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return fmt.Sprintf(`{"error": %q}`, err.Error())
	}
	return string(out)
}

// CompareJSON is the machine-readable form of the three-theory comparison.
type CompareJSON struct {
	Tool      string  `json:"tool"`
	Command   string  `json:"command"`
	Label     string  `json:"label"`
	WorkIndex float64 `json:"work_index_kwh_per_st"`
	FeedUm    float64 `json:"feed_um"`
	ProductUm float64 `json:"product_um"`
	Bond      float64 `json:"bond_kwh_per_st"`
	Rittinger float64 `json:"rittinger_kwh_per_st"`
	Kick      float64 `json:"kick_kwh_per_st"`
	Middle    string  `json:"middle_theory"`
}

// RenderCompareJSON serialises a CompareReport as indented JSON.
func RenderCompareJSON(r CompareReport) string {
	payload := CompareJSON{
		Tool:      "bond-wi",
		Command:   "compare",
		Label:     r.Label,
		WorkIndex: r.WorkIndex,
		FeedUm:    r.FeedUm,
		ProductUm: r.ProductUm,
		Bond:      r.Bond,
		Rittinger: r.Rittinger,
		Kick:      r.Kick,
		Middle:    r.Middle.String(),
	}
	out, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return fmt.Sprintf(`{"error": %q}`, err.Error())
	}
	return string(out)
}
