package report

import (
	"strings"
	"testing"

	"bond-wi/internal/bond"
)

func TestRenderWorkReportContainsNumbers(t *testing.T) {
	w := bond.Work(11.5, 2000, 75)
	r := RenderWork(WorkReport{
		Label:                  "ore ball mill",
		WorkIndexKwhPerSt:      11.5,
		FeedUm:                 2000,
		ProductUm:              75,
		SpecificEnergyKwhPerSt: w,
		Kernel:                 bond.BondKernel(2000, 75),
		ReductionRatio:         bond.ReductionRatio(2000, 75),
		PercentageReduction:    bond.PercentageReduction(2000, 75),
	})
	for _, want := range []string{
		TitleWork,
		"ore ball mill",
		FormatFloat(w),
		UnitKwhPerSt,
		FormatFloat(bond.BondKernel(2000, 75)),
	} {
		if !strings.Contains(r, want) {
			t.Errorf("RenderWork missing %q in output:\n%s", want, r)
		}
	}
}

func TestRenderWorkVolumeBasis(t *testing.T) {
	r := RenderWork(WorkReport{
		Label:                  "vol",
		WorkIndexKwhPerSt:      11.5,
		FeedUm:                 2000,
		ProductUm:              75,
		SpecificEnergyKwhPerSt: bond.Work(11.5, 2000, 75),
		Kernel:                 bond.BondKernel(2000, 75),
		ReductionRatio:         bond.ReductionRatio(2000, 75),
		PercentageReduction:    bond.PercentageReduction(2000, 75),
		VolumeFactor:           2.65,
	})
	if !strings.Contains(r, UnitKwhPerM3) {
		t.Errorf("RenderWork volume basis missing %q:\n%s", UnitKwhPerM3, r)
	}
	if strings.Contains(r, "Basis: mass") {
		t.Errorf("RenderWork volume basis still claims mass basis:\n%s", r)
	}
}

func TestRenderCompareTable(t *testing.T) {
	c := bond.Compare(11.5, 2000, 75)
	r := RenderCompare(FromComparison(c, "ore ball mill"))
	for _, want := range []string{"Rittinger", "Bond", "Kick", "10/P - 10/F", "ln(F/P)", FormatFloat(c.Bond)} {
		if !strings.Contains(r, want) {
			t.Errorf("RenderCompare missing %q in output:\n%s", want, r)
		}
	}
}

func TestRenderInversionCarriesWi(t *testing.T) {
	w := bond.Work(11.5, 2000, 75)
	inv, err := bond.InvertWorkIndex(w, 2000, 75)
	if err != nil {
		t.Fatalf("InvertWorkIndex: unexpected error %v", err)
	}
	r := RenderInversion(InversionReport{
		Label:                  "invert",
		SpecificEnergyKwhPerSt: w,
		FeedUm:                 2000,
		ProductUm:              75,
		Kernel:                 bond.BondKernel(2000, 75),
		InvertedWorkIndex:      inv,
	})
	if !strings.Contains(r, TitleInvert) {
		t.Errorf("RenderInversion missing title:\n%s", r)
	}
	if !strings.Contains(r, FormatFloat(inv)) {
		t.Errorf("RenderInversion missing Wi %v:\n%s", FormatFloat(inv), r)
	}
}

func TestRenderScalingListsChecks(t *testing.T) {
	checks := bond.ScalingChecks(11.5, 2000, 75)
	r := RenderScaling(FromScalingChecks(checks, "ore ball mill"))
	for _, c := range checks {
		if !strings.Contains(r, c.Label) {
			t.Errorf("RenderScaling missing label %q:\n%s", c.Label, r)
		}
	}
}

func TestTableAlign(t *testing.T) {
	tbl := &Table{Header: []string{"A", "B"}}
	tbl.Add("1", "long value")
	out := tbl.String()
	if !strings.Contains(out, "-") {
		t.Errorf("table missing separator line:\n%s", out)
	}
	if !strings.Contains(out, "long value") {
		t.Errorf("table missing cell:\n%s", out)
	}
}

func TestRenderWorkJSON(t *testing.T) {
	w := bond.Work(11.5, 2000, 75)
	r := RenderWorkJSON(WorkReport{
		Label:                  "ore ball mill",
		WorkIndexKwhPerSt:      11.5,
		FeedUm:                 2000,
		ProductUm:              75,
		SpecificEnergyKwhPerSt: w,
		Kernel:                 bond.BondKernel(2000, 75),
		ReductionRatio:         bond.ReductionRatio(2000, 75),
		PercentageReduction:    bond.PercentageReduction(2000, 75),
	})
	for _, want := range []string{`"w_kwh_per_st"`, `"kernel"`, `"basis": "mass"`} {
		if !strings.Contains(r, want) {
			t.Errorf("RenderWorkJSON missing %q:\n%s", want, r)
		}
	}
}

func TestRenderCompareJSON(t *testing.T) {
	c := bond.Compare(11.5, 2000, 75)
	r := RenderCompareJSON(FromComparison(c, "ore ball mill"))
	for _, want := range []string{`"bond_kwh_per_st"`, `"rittinger_kwh_per_st"`, `"kick_kwh_per_st"`} {
		if !strings.Contains(r, want) {
			t.Errorf("RenderCompareJSON missing %q:\n%s", want, r)
		}
	}
}

func TestDensityReportRenders(t *testing.T) {
	res, err := bond.Density(11.5, 2000, 75, 2.65)
	if err != nil {
		t.Fatalf("Density: unexpected error %v", err)
	}
	r := RenderDensity(DensityReport{
		Label:             "density",
		FeedUm:            2000,
		ProductUm:         75,
		WorkIndexKwhPerSt: 11.5,
		DensityTPerM3:     2.65,
		MassKwhPerSt:      res.MassKwhPerSt,
		MassKwhPerTonne:   res.MassKwhPerTonne,
		VolumeKwhPerM3:    res.VolumeKwhPerM3,
	})
	for _, want := range []string{UnitKwhPerSt, UnitKwhPerT, UnitKwhPerM3} {
		if !strings.Contains(r, want) {
			t.Errorf("RenderDensity missing %q:\n%s", want, r)
		}
	}
}
