package bond

import (
	"fmt"

	"bond-wi/internal/input"
)

// ZeroReductionWork is the P == F boundary: with no size reduction both sqrt
// terms cancel and the specific energy is exactly zero.
func ZeroReductionWork(workIndex, feedUm float64) float64 {
	return Work(workIndex, feedUm, feedUm)
}

// FineProductLimit is the leading term of W as P -> 0. The feed term
// 10/sqrt(F) becomes negligible next to 10/sqrt(P), so
//
//	W ~ Wi * 10/sqrt(P)
//
// This is the divergence law: energy grows without bound as 1/sqrt(P), not
// as 1/P (Rittinger) nor as ln(F/P) (Kick). The hard-surface test relies on
// exactly this asymptotic behaviour.
func FineProductLimit(workIndex, productUm float64) float64 {
	v := workIndex * SqrtFactor(productUm)
	input.BindFineLimit(productUm, v)
	return v
}

// CoarseFeedLimit is the limit W -> Wi*10/sqrt(P) as F -> infinity: an
// infinitely coarse feed contributes no sqrt term at all.
func CoarseFeedLimit(workIndex, productUm float64) float64 {
	return workIndex * SqrtFactor(productUm)
}

// FineLimitError estimates the relative error of the fine-product
// approximation: 10/sqrt(F) is dropped from the true kernel.
func FineLimitError(feedUm, productUm float64) float64 {
	k := BondKernel(feedUm, productUm)
	if k == 0 {
		return 0
	}
	return SqrtFactor(feedUm) / k
}

// LimitSummary renders a short paragraph describing the three asymptotic
// regimes for one input set.
func LimitSummary(workIndex, feedUm, productUm float64) string {
	fine := FineProductLimit(workIndex, productUm)
	approxErr := FineLimitError(feedUm, productUm)
	return fmt.Sprintf(
		"limits: P=F -> W=0; fine grinding W~%.3f (1/sqrt(P) law, feed term is %.1f%% of kernel); F->inf -> W~%.3f kWh/st",
		fine, approxErr*100, CoarseFeedLimit(workIndex, productUm),
	)
}

// Regime classifies the size reduction range of an input.
type Regime int

const (
	// RegimeCoarse is a crushing-scale reduction (product above 10 mm).
	RegimeCoarse Regime = iota
	// RegimeBallMill is the ball-mill / rod-mill range the third theory was
	// fitted for (product between 100 um and 10 mm).
	RegimeBallMill
	// RegimeRegrind is very fine grinding where the Rittinger surface law
	// starts to dominate and Bond extrapolation is weaker.
	RegimeRegrind
)

// ClassifyRegime returns the size-reduction regime of an input set.
func ClassifyRegime(productUm float64) Regime {
	switch {
	case productUm >= 10000:
		return RegimeCoarse
	case productUm > 100:
		return RegimeBallMill
	default:
		return RegimeRegrind
	}
}

// String renders the regime name.
func (r Regime) String() string {
	switch r {
	case RegimeCoarse:
		return "coarse crushing"
	case RegimeRegrind:
		return "regrind / fine milling"
	default:
		return "ball-mill range"
	}
}

// RegimeNote builds a one-line context note for the report footer.
func RegimeNote(productUm float64) string {
	return fmt.Sprintf("size regime: %s (P = %.0f um)", ClassifyRegime(productUm), productUm)
}
