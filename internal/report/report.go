package report

import (
	"fmt"
	"strings"

	"bond-wi/internal/bond"
)

// WorkReport carries everything the work report needs to print.
type WorkReport struct {
	Label                  string
	WorkIndexKwhPerSt      float64
	FeedUm                 float64
	ProductUm              float64
	SpecificEnergyKwhPerSt float64
	Kernel                 float64
	ReductionRatio         float64
	PercentageReduction    float64
	VolumeFactor           float64 // 1.0 for mass basis, density for volume basis
}

// RenderWork prints the headline work result: inputs, kernel, specific
// energy on the selected basis, plus a hint when a volume basis is active.
func RenderWork(r WorkReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", TitleWork)
	fmt.Fprintf(&b, "%s\n\n", r.Label)
	fmt.Fprintf(&b, "  Feed 80%% passing size  F  = %.3f %s\n", r.FeedUm, UnitMicron)
	fmt.Fprintf(&b, "  Product 80%% passing size P  = %.3f %s\n", r.ProductUm, UnitMicron)
	fmt.Fprintf(&b, "  Work index              Wi = %.3f %s\n", r.WorkIndexKwhPerSt, UnitKwhPerSt)
	fmt.Fprintf(&b, "  Size-reduction kernel 10/sqrt(P)-10/sqrt(F) = %.6f\n", r.Kernel)
	fmt.Fprintf(&b, "  Reduction ratio F/P = %.2f  (%.2f%% reduced)\n",
		r.ReductionRatio, r.PercentageReduction)
	if r.VolumeFactor > 1 {
		fmt.Fprintf(&b, "  Basis: volume (density %.3f t/m^3)\n", r.VolumeFactor)
		fmt.Fprintf(&b, "  Specific energy W = %.3f %s (= %.3f %s x %.3f)\n",
			r.SpecificEnergyKwhPerSt*r.VolumeFactor, UnitKwhPerM3,
			r.SpecificEnergyKwhPerSt, UnitKwhPerSt, r.VolumeFactor)
	} else {
		fmt.Fprintf(&b, "  Basis: mass\n")
		fmt.Fprintf(&b, "  Specific energy W = %.3f %s\n", r.SpecificEnergyKwhPerSt, UnitKwhPerSt)
		fmt.Fprintf(&b, "  Specific energy W = %.3f %s\n",
			bond.MassKwhPerTonne(r.SpecificEnergyKwhPerSt), UnitKwhPerT)
	}
	out := b.String()
	sealWorkPipe(r)
	return out
}
