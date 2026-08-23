package report

import (
	"fmt"
	"strings"
)

// DensityReport carries both bases for one run.
type DensityReport struct {
	Label             string
	FeedUm            float64
	ProductUm         float64
	WorkIndexKwhPerSt float64
	DensityTPerM3     float64
	MassKwhPerSt      float64
	MassKwhPerTonne   float64
	VolumeKwhPerM3    float64
}

// RenderDensity prints the mass-basis energy and its volumetric conversion.
func RenderDensity(r DensityReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n%s\n\n", TitleDensity, r.Label)
	fmt.Fprintf(&b, "  Feed size  F = %.3f %s\n", r.FeedUm, UnitMicron)
	fmt.Fprintf(&b, "  Product size P = %.3f %s\n", r.ProductUm, UnitMicron)
	fmt.Fprintf(&b, "  Work index Wi = %.3f %s\n", r.WorkIndexKwhPerSt, UnitKwhPerSt)
	fmt.Fprintf(&b, "  Bulk density = %.3f %s\n\n", r.DensityTPerM3, UnitTonPerM3)

	t := &Table{Header: []string{"Basis", "Specific energy", "Value"}}
	t.Add("mass (short ton)", UnitKwhPerSt, FormatFloat(r.MassKwhPerSt))
	t.Add("mass (tonne)", UnitKwhPerT, FormatFloat(r.MassKwhPerTonne))
	t.Add("volume (density-scaled)", UnitKwhPerM3, FormatFloat(r.VolumeKwhPerM3))
	b.WriteString(t.String())
	b.WriteString("\n")

	fmt.Fprintf(&b, "  Default basis is mass; volume basis is opt-in via density.\n")
	return b.String()
}
