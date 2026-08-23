package report

import (
	"fmt"
	"strings"
)

// InversionReport carries the inputs and the recovered work index.
type InversionReport struct {
	Label                  string
	SpecificEnergyKwhPerSt float64
	FeedUm                 float64
	ProductUm              float64
	Kernel                 float64
	InvertedWorkIndex      float64
}

// RenderInversion prints the derived work index, showing the exact division
// that produced it so a reader can reproduce the number by hand.
func RenderInversion(r InversionReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", TitleInvert)
	fmt.Fprintf(&b, "%s\n\n", r.Label)
	fmt.Fprintf(&b, "  Measured specific energy W = %.3f %s\n", r.SpecificEnergyKwhPerSt, UnitKwhPerSt)
	fmt.Fprintf(&b, "  Feed size  F = %.3f %s\n", r.FeedUm, UnitMicron)
	fmt.Fprintf(&b, "  Product size P = %.3f %s\n", r.ProductUm, UnitMicron)
	fmt.Fprintf(&b, "  Kernel 10/sqrt(P)-10/sqrt(F) = %.6f\n", r.Kernel)
	fmt.Fprintf(&b, "  Inverted work index Wi = W / kernel = %.3f %s\n",
		r.InvertedWorkIndex, UnitKwhPerSt)
	return b.String()
}

// RenderInversionCompact prints a single-line summary used by the work
// subcommand when --invert is requested alongside the forward run.
func RenderInversionCompact(r InversionReport) string {
	return fmt.Sprintf("  inverted Wi = %.3f %s (from W=%.3f, F=%.0f, P=%.0f %s)\n",
		r.InvertedWorkIndex, UnitKwhPerSt, r.SpecificEnergyKwhPerSt, r.FeedUm, r.ProductUm, UnitMicron)
}
