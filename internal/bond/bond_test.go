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

// TestEqualSizesGiveZeroWork checks the first cross rule: P -> F drives
// W -> 0 because both sqrt terms cancel exactly.
func TestEqualSizesGiveZeroWork(t *testing.T) {
	w := Work(testWi, testF, testF)
	if w != 0 {
		t.Errorf("Work(F,P=F) = %v, want 0", w)
	}
}

// TestDoubleWorkIndexDoublesWork checks the second cross rule: doubling Wi
// doubles W, since Wi enters the Bond equation linearly.
func TestDoubleWorkIndexDoublesWork(t *testing.T) {
	base := Work(testWi, testF, testP)
	doubled := Work(2*testWi, testF, testP)
	want := 2 * base
	if math.Abs(doubled-want) > 1e-9 {
		t.Errorf("Work(2*Wi) = %v, want %v (2x base %v)", doubled, want, base)
	}
}

// TestQuarterProductRaisesWork checks that P -> F/4 halves sqrt(P), doubles
// the 10/sqrt(P) term and therefore raises W.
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

// TestCoarserFeedRaisesWork checks that a coarser feed (larger F, same P)
// slightly raises W because the subtractive term 10/sqrt(F) shrinks.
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

// TestFineGrindSquareRootLawAndInversion is the hard surface: the energy for
// a very fine product must follow 10/sqrt(P) (not 10/P) and the inverted
// work index must come back out consistently. Replacing sqrt(P) by P in the
// kernel would make W drop far below the correct value and break the
// inversion, so this single test pins both.
func TestFineGrindSquareRootLawAndInversion(t *testing.T) {
	feed := 2000.0
	product := 10.0
	w := Work(testWi, feed, product)

	// Correct law: Wi*(10/sqrt(10) - 10/sqrt(2000)).
	want := testWi * (10/math.Sqrt(10) - 10/math.Sqrt(2000))
	if math.Abs(w-want) > 1e-9 {
		t.Errorf("Work at P=10 = %v, want %v (sqrt law)", w, want)
	}

	// A 10/P mix-up would give roughly Wi*(10/10 - 10/2000) ~ 11.44,
	// far below the sqrt-law value ~ 33.79.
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

// TestInversionRecoversWorkIndex checks that inverting the forward energy
// reproduces the input work index for a normal ball-mill example.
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

// TestMicronMillimeterFactor pins the unit conversion: reading the same
// sizes in mm as if they were um shifts sqrt(P) by sqrt(1000), so the two
// calculations must differ by roughly that factor, not be equal.
func TestMicronMillimeterFactor(t *testing.T) {
	// The example feed 2 mm / product 0.075 mm normalise to 2000/75 um.
	wMicrons := Work(testWi, 2000.0, 75.0)
	// The same numbers misread as micrometres.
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

// TestKickRittingerOrdering checks the companion laws evaluate their own
// formulas and that for very fine grinding the Bond prediction sits between
// the Rittinger (surface) and Kick (volume) predictions.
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

// TestScalingChecksCount verifies the cross-check table covers the four
// single-input perturbations.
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

// TestDensityConversion checks the volumetric conversion rescales the mass
// basis energy by the bulk density.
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

// TestDensityInversion checks that a volumetric measurement inverted with
// the same density recovers the work index.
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

// TestSensitivityDerivatives pins the analytic derivatives of the Bond law:
// dW/dP is negative (finer product raises W), dW/dF is positive (coarser
// feed raises W) and Wi has unit elasticity.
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

// TestLimitsBehavior checks the asymptotic behaviour the cross rules rely
// on: P=F gives zero, very fine grinding follows 1/sqrt(P), and an
// infinitely coarse feed leaves only the product term.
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

// TestKernelConsistency checks the shared kernel building blocks agree with
// the literal formulas.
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
