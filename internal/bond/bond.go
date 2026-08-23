// Package bond implements the three classical comminution energy theories,
// with the Bond third theory as the primary calculation.
//
// Bond's third theory relates the specific energy W (kWh per short ton) to
// the 80% passing feed and product sizes F and P (micrometres) and the work
// index Wi:
//
//	W = Wi * (10/sqrt(P) - 10/sqrt(F))
//
// The package also provides the Rittinger first theory (10/P - 10/F) and the
// Kick second theory (ln(F/P)) as separate comparison commands, plus work
// index inversion, volumetric density conversion and scaling cross-checks.
package bond

import (
	"math"
)

// Work computes the Bond specific energy in kWh per short ton:
//
//	W = Wi * (10/sqrt(P) - 10/sqrt(F))
//
// The caller must already have validated F > 0, P > 0, Wi > 0 and P <= F.
func Work(workIndex, feedUm, productUm float64) float64 {
	return workIndex * BondKernel(feedUm, productUm)
}

// WorkFromSpec is a convenience wrapper for callers that hold normalised
// micrometre sizes and want a one-line entry point.
func WorkFromSpec(workIndex, feedUm, productUm float64) float64 {
	return Work(workIndex, feedUm, productUm)
}

// PercentageReduction is the size reduction ratio P/F expressed as a
// percentage of the feed retained. It accompanies the energy value so users
// can sanity-check that a small W really corresponds to a mild reduction.
func PercentageReduction(feedUm, productUm float64) float64 {
	if feedUm <= 0 {
		return 0
	}
	return (1 - productUm/feedUm) * 100
}

// ReductionRatio is F/P, the classical dimensionless measure of how many
// stages the comminution pass has effectively performed.
func ReductionRatio(feedUm, productUm float64) float64 {
	if productUm <= 0 {
		return math.Inf(1)
	}
	return feedUm / productUm
}
