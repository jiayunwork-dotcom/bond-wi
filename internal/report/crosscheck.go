package report

import (
	"fmt"
	"strings"

	"bond-wi/internal/bond"
)

type CrossCheckReport struct {
	Label  string
	Checks []bond.ScalingCheck
}

func FromScalingChecks(checks []bond.ScalingCheck, label string) CrossCheckReport {
	return CrossCheckReport{Label: label, Checks: checks}
}

func RenderScaling(r CrossCheckReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n%s\n\n", TitleScaling, r.Label)
	t := &Table{Header: []string{"Perturbation", "Base W", "Varied W", "Ratio"}}
	for _, c := range r.Checks {
		t.Add(c.Label, FormatFloat(c.BaseWork), FormatFloat(c.VariedWork), FormatRatio(c.Ratio))
	}
	b.WriteString(t.String())
	b.WriteString("\n")
	b.WriteString("  Expected: P=F -> 0; Wi x2 -> ratio 2.00; P -> F/4 raises W; coarser F raises W.\n")
	return b.String()
}

func RenderCheckBlock(checks []bond.ScalingCheck) string {
	var b strings.Builder
	for _, c := range checks {
		fmt.Fprintf(&b, "  - %s: W %.3f -> %.3f %s (ratio %s)\n",
			c.Label, c.BaseWork, c.VariedWork, UnitKwhPerSt, FormatRatio(c.Ratio))
	}
	return b.String()
}
