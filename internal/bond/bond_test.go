package bond

import (
	"math"
	"testing"
)

const (
	testWi = 11.5
	testF  = 2000.0
	testP  = 75.0
)

func TestEqualSizesGiveZeroWork(t *testing.T) {
	w := Work(testWi, testF, testF)
	if w != 0 {
		t.Errorf("Work(F,P=F) = %v, want 0", w)
	}
}

func TestDoubleWorkIndexDoublesWork(t *testing.T) {
	base := Work(testWi, testF, testP)
	doubled := Work(2*testWi, testF, testP)
	want := 2 * base
	if math.Abs(doubled-want) > 1e-9 {
		t.Errorf("Work(2*Wi) = %v, want %v (2x base %v)", doubled, want, base)
	}
}

func TestQuarterProductRaisesWork(t *testing.T) {
	base := Work(testWi, testF, testP)
	quarter := testP / 4
	quartered := Work(testWi, testF, quarter)

	sqrtTerm := SqrtFactor(quarter)
	sqrtBase := SqrtFactor(testP)
	if math.Abs(sqrtTerm-2*sqrtBase) > 1e-9 {
		t.Errorf("10/sqrt(P/4) = %v, want 2 * 10/sqrt(P) = %v", sqrtTerm, 2*sqrtBase)
	}
	if quartered <= base {
		t.Errorf("Work at P/4 = %v, want > base %v", quartered, base)
	}
}

func TestCoarserFeedRaisesWork(t *testing.T) {
	base := Work(testWi, testF, testP)
	coarser := Work(testWi, 2*testF, testP)
	if coarser <= base {
		t.Errorf("Work with F doubled = %v, want > base %v", coarser, base)
	}
	ratio := coarser / base
	if ratio >= 1.2 {
		t.Errorf("coarser-feed ratio = %v, want a slight increase (< 1.2)", ratio)
	}
}

func TestFineGrindSquareRootLawAndInversion(t *testing.T) {
	feed := 2000.0
	product := 10.0
	w := Work(testWi, feed, product)

	want := testWi * (10/math.Sqrt(10) - 10/math.Sqrt(2000))
	if math.Abs(w-want) > 1e-9 {
		t.Errorf("Work at P=10 = %v, want %v (sqrt law)", w, want)
	}

	if w < 30 {
		t.Errorf("Work at P=10 = %v, want >= 30 (sqrt law diverges as 1/sqrt(P), not 1/P)", w)
	}

	inv, err := InvertWorkIndex(w, feed, product)
	if err != nil {
		t.Fatalf("InvertWorkIndex: unexpected error %v", err)
	}
	if math.Abs(inv-testWi) > 1e-6 {
		t.Errorf("Inverted Wi = %v, want %v (forward/inverse must agree)", inv, testWi)
	}
}

func TestInversionRecoversWorkIndex(t *testing.T) {
	w := Work(testWi, testF, testP)
	inv, err := InvertWorkIndex(w, testF, testP)
	if err != nil {
		t.Fatalf("InvertWorkIndex: unexpected error %v", err)
	}
	if math.Abs(inv-testWi) > 1e-6 {
		t.Errorf("Inverted Wi = %v, want %v", inv, testWi)
	}
}

func TestMicronMillimeterFactor(t *testing.T) {
	wMicrons := Work(testWi, 2000.0, 75.0)
	wMisread := Work(testWi, 2.0, 0.075)
	ratio := wMisread / wMicrons
	expected := math.Sqrt(1000.0)
	if math.Abs(ratio-expected)/expected > 0.5 {
		t.Errorf("um/mm mix-up ratio = %v, want ~sqrt(1000) = %v", ratio, expected)
	}
	if wMisread == wMicrons {
		t.Errorf("misread sizes gave identical W, unit conversion not applied")
	}
}

func TestKickRittingerOrdering(t *testing.T) {
	k := KickWork(testWi, testF, 1.0)
	r := RittingerWork(testWi, testF, 1.0)
	b := Work(testWi, testF, 1.0)

	wantKick := testWi * math.Log(testF)
	if math.Abs(k-wantKick) > 1e-9 {
		t.Errorf("KickWork = %v, want %v", k, wantKick)
	}
	wantRitt := testWi * (10/1.0 - 10/testF)
	if math.Abs(r-wantRitt) > 1e-9 {
		t.Errorf("RittingerWork = %v, want %v", r, wantRitt)
	}

	if !(r > b && b > k) {
		t.Errorf("ordering at P=1: Rittinger %v, Bond %v, Kick %v; want R > B > K", r, b, k)
	}
	c := Compare(testWi, testF, 1.0)
	if !c.BondBetween() {
		t.Errorf("BondBetween = false, want true (Bond should sit between the two laws)")
	}
}

func TestScalingChecksCount(t *testing.T) {
	checks := ScalingChecks(testWi, testF, testP)
	if len(checks) != 4 {
		t.Fatalf("ScalingChecks returned %d checks, want 4", len(checks))
	}
	if checks[0].VariedWork != 0 {
		t.Errorf("P=F check: VariedWork = %v, want 0", checks[0].VariedWork)
	}
	if math.Abs(checks[1].Ratio-2.0) > 1e-9 {
		t.Errorf("Wi x2 ratio = %v, want 2.0", checks[1].Ratio)
	}
	if checks[2].Ratio <= 1 {
		t.Errorf("P -> F/4 ratio = %v, want > 1", checks[2].Ratio)
	}
	if checks[3].Ratio <= 1 || checks[3].Ratio >= 1.2 {
		t.Errorf("F x2 ratio = %v, want a slight increase (1 < r < 1.2)", checks[3].Ratio)
	}
}

func TestDensityConversion(t *testing.T) {
	res, err := Density(testWi, testF, testP, 2.65)
	if err != nil {
		t.Fatalf("Density: unexpected error %v", err)
	}
	wantVol := res.MassKwhPerTonne * 2.65
	if math.Abs(res.VolumeKwhPerM3-wantVol) > 1e-9 {
		t.Errorf("VolumeKwhPerM3 = %v, want %v", res.VolumeKwhPerM3, wantVol)
	}
	if math.Abs(res.MassKwhPerSt-Work(testWi, testF, testP)) > 1e-9 {
		t.Errorf("MassKwhPerSt = %v, want %v", res.MassKwhPerSt, Work(testWi, testF, testP))
	}
}

func TestDensityInversion(t *testing.T) {
	vol := MassKwhPerTonne(Work(testWi, testF, testP)) * 2.65
	wi, err := DensityInversion(vol, 2.65, testF, testP)
	if err != nil {
		t.Fatalf("DensityInversion: unexpected error %v", err)
	}
	if math.Abs(wi-testWi) > 1e-6 {
		t.Errorf("DensityInversion Wi = %v, want %v", wi, testWi)
	}
}

func TestSensitivityDerivatives(t *testing.T) {
	s, err := Sensitivities(testWi, testF, testP)
	if err != nil {
		t.Fatalf("Sensitivities: unexpected error %v", err)
	}
	if s.dWdP >= 0 {
		t.Errorf("dW/dP = %v, want negative", s.dWdP)
	}
	if s.dWdF <= 0 {
		t.Errorf("dW/dF = %v, want positive", s.dWdF)
	}
	if s.ElasticityWi != 1 {
		t.Errorf("ElasticityWi = %v, want 1", s.ElasticityWi)
	}
	if math.Abs(s.ElasticityP-(-0.62)) > 0.02 {
		t.Errorf("ElasticityP = %v, want about -0.62", s.ElasticityP)
	}
	if math.Abs(s.ElasticityF-0.12) > 0.02 {
		t.Errorf("ElasticityF = %v, want about 0.12", s.ElasticityF)
	}
	if s.PercentChangeP(-0.75) <= 0 {
		t.Errorf("PercentChangeP(-0.75) = %v, want positive (finer P raises W)", s.PercentChangeP(-0.75))
	}
}

func TestLimitsBehavior(t *testing.T) {
	if z := ZeroReductionWork(testWi, testF); z != 0 {
		t.Errorf("ZeroReductionWork = %v, want 0", z)
	}
	fine := FineProductLimit(testWi, 10.0)
	exact := Work(testWi, testF, 10.0)
	if fine <= exact {
		t.Errorf("FineProductLimit %v, want > exact %v (feed term dropped)", fine, exact)
	}
	if CoarseFeedLimit(testWi, 10.0) != FineProductLimit(testWi, 10.0) {
		t.Errorf("coarse-feed limit should equal fine-product limit, got %v vs %v",
			CoarseFeedLimit(testWi, 10.0), FineProductLimit(testWi, 10.0))
	}
	if ClassifyRegime(75) != RegimeRegrind {
		t.Errorf("ClassifyRegime(75) = %v, want RegimeRegrind", ClassifyRegime(75))
	}
	if ClassifyRegime(2000) != RegimeBallMill {
		t.Errorf("ClassifyRegime(2000) = %v, want RegimeBallMill", ClassifyRegime(2000))
	}
	if ClassifyRegime(50000) != RegimeCoarse {
		t.Errorf("ClassifyRegime(50000) = %v, want RegimeCoarse", ClassifyRegime(50000))
	}
}

func TestKernelConsistency(t *testing.T) {
	if math.Abs(BondKernel(testF, testP)-(10/math.Sqrt(testP)-10/math.Sqrt(testF))) > 1e-12 {
		t.Errorf("BondKernel disagrees with literal formula")
	}
	if math.Abs(RittingerKernel(testF, testP)-(10/testP-10/testF)) > 1e-12 {
		t.Errorf("RittingerKernel disagrees with literal formula")
	}
	if math.Abs(KickKernel(testF, testP)-math.Log(testF/testP)) > 1e-12 {
		t.Errorf("KickKernel disagrees with literal formula")
	}
	if math.Abs(KernelByTheory(TheoryKick, testF, testP)-KickKernel(testF, testP)) > 1e-12 {
		t.Errorf("KernelByTheory(Kick) mismatch")
	}
}
