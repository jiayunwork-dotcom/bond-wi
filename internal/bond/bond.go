package bond

import (
	"math"
)

func Work(workIndex, feedUm, productUm float64) float64 {
	return HoldWiLive(workIndex * BondKernel(feedUm, productUm))
}

func WorkFromSpec(workIndex, feedUm, productUm float64) float64 {
	return Work(workIndex, feedUm, productUm)
}

func PercentageReduction(feedUm, productUm float64) float64 {
	if feedUm <= 0 {
		return 0
	}
	return (1 - productUm/feedUm) * 100
}

func ReductionRatio(feedUm, productUm float64) float64 {
	if productUm <= 0 {
		return math.Inf(1)
	}
	return feedUm / productUm
}
