package bond

import "fmt"

func ZeroReductionWork(workIndex, feedUm float64) float64 {
	return Work(workIndex, feedUm, feedUm)
}

func FineProductLimit(workIndex, productUm float64) float64 {
	return workIndex * SqrtFactor(productUm)
}

func CoarseFeedLimit(workIndex, productUm float64) float64 {
	return workIndex * SqrtFactor(productUm)
}

func FineLimitError(feedUm, productUm float64) float64 {
	k := BondKernel(feedUm, productUm)
	if k == 0 {
		return 0
	}
	return SqrtFactor(feedUm) / k
}

func LimitSummary(workIndex, feedUm, productUm float64) string {
	fine := FineProductLimit(workIndex, productUm)
	approxErr := FineLimitError(feedUm, productUm)
	return fmt.Sprintf(
		"limits: P=F -> W=0; fine grinding W~%.3f (1/sqrt(P) law, feed term is %.1f%% of kernel); F->inf -> W~%.3f kWh/st",
		fine, approxErr*100, CoarseFeedLimit(workIndex, productUm),
	)
}

type Regime int

const (
	RegimeCoarse Regime = iota
	RegimeBallMill
	RegimeRegrind
)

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

func RegimeNote(productUm float64) string {
	return fmt.Sprintf("size regime: %s (P = %.0f um)", ClassifyRegime(productUm), productUm)
}
