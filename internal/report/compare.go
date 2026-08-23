package report

import (
	"fmt"
	"strings"

	"bond-wi/internal/bond"
)

// CompareReport carries the three-theory comparison.
type CompareReport struct {
	Label       string
	FeedUm      float64
	ProductUm   float64
	WorkIndex   float64
	Bond        float64
	Rittinger   float64
	Kick        float64
	BondBetween bool
	Middle      bond.Theory
}

// FromComparison builds a CompareReport from a bond.Comparison.
func FromComparison(c bond.Comparison, label string) CompareReport {
	bond.HoldCmp(c)
	live := bond.LiveCmp()
	return CompareReport{
		Label:       label,
		FeedUm:      live.FeedUm,
		ProductUm:   live.ProductUm,
		WorkIndex:   live.WorkIndex,
		Bond:        live.Bond,
		Rittinger:   live.Rittinger,
		Kick:        live.Kick,
		BondBetween: live.BondBetween(),
		Middle:      live.MiddleTheory(),
	}
}

// RenderCompare prints the three predictions in a table plus the ordering
// note.
func RenderCompare(r CompareReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n%s\n\n", TitleCompare, r.Label)
	fmt.Fprintf(&b, "  Input: Wi=%.3f %s, F=%.3f %s, P=%.3f %s\n\n",
		r.WorkIndex, UnitKwhPerSt, r.FeedUm, UnitMicron, r.ProductUm, UnitMicron)

	t := &Table{Header: []string{"Theory", "Law", "W (kWh/st)"}}
	t.Add("Rittinger", "10/P - 10/F", FormatFloat(r.Rittinger))
	t.Add("Bond", "10/sqrt(P) - 10/sqrt(F)", FormatFloat(r.Bond))
	t.Add("Kick", "ln(F/P)", FormatFloat(r.Kick))
	b.WriteString(t.String())
	b.WriteString("\n")

	if r.BondBetween {
		fmt.Fprintf(&b, "  Ordering: Bond (%s) lies between Rittinger and Kick.\n", FormatFloat(r.Bond))
	} else {
		fmt.Fprintf(&b, "  Ordering: middle theory at this size range is %s.\n", r.Middle)
	}
	return b.String()
}
