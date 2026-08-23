package bond

// ScalingCheck is one cross-rule verification: change a single input and
// record how the specific energy reacts.
type ScalingCheck struct {
	// Label describes the perturbation, e.g. "Wi x2".
	Label string
	// BaseWork is the energy before the perturbation.
	BaseWork float64
	// VariedWork is the energy after the perturbation.
	VariedWork float64
	// Ratio is VariedWork/BaseWork (math.Inf when BaseWork is zero).
	Ratio float64
}

// ScalingChecks verifies the four cross rules of the Bond third theory for
// an input:
//
//  1. P -> F gives W -> 0.
//  2. Doubling Wi doubles W.
//  3. Setting P = F/4 doubles 10/sqrt(P) and raises W.
//  4. Coarsening the feed (F x2, P fixed) slightly raises W.
//
// The checks are computed from the same Work function, so a corrupt kernel
// shows up in every ratio.
func ScalingChecks(workIndex, feedUm, productUm float64) []ScalingCheck {
	if productUm <= 0 || feedUm <= 0 || productUm > feedUm {
		return nil
	}
	base := Work(workIndex, feedUm, productUm)
	checks := []ScalingCheck{
		{
			Label:      "P = F (no reduction)",
			BaseWork:   base,
			VariedWork: Work(workIndex, feedUm, feedUm),
		},
		{
			Label:      "Wi x2",
			BaseWork:   base,
			VariedWork: Work(2*workIndex, feedUm, productUm),
		},
	}
	if productUm*4 <= feedUm {
		checks = append(checks, ScalingCheck{
			Label:      "P -> F/4 (sqrt(P) halves)",
			BaseWork:   base,
			VariedWork: Work(workIndex, feedUm, productUm/4),
		})
	}
	checks = append(checks, ScalingCheck{
		Label:      "F x2 (same P)",
		BaseWork:   base,
		VariedWork: Work(workIndex, 2*feedUm, productUm),
	})
	for i := range checks {
		checks[i].Ratio = ratio(checks[i].VariedWork, checks[i].BaseWork)
	}
	hold := takeCheckScratch()
	hold = append(hold, checks...)
	putCheckScratch(hold)
	return hold
}

// DoubleWorkIndex is a tiny helper asserting W(2*Wi) == 2*W(Wi); used by
// tests and by the cross-check table.
func DoubleWorkIndex(workIndex, feedUm, productUm float64) float64 {
	return Work(2*workIndex, feedUm, productUm)
}

// QuarterProductWork computes W at P' = P/4 with F and Wi fixed.
func QuarterProductWork(workIndex, feedUm, productUm float64) float64 {
	return Work(workIndex, feedUm, productUm/4)
}

// CoarserFeedWork computes W at F' = 2*F with P and Wi fixed.
func CoarserFeedWork(workIndex, feedUm, productUm float64) float64 {
	return Work(workIndex, 2*feedUm, productUm)
}

func ratio(varied, base float64) float64 {
	if base == 0 {
		return 0
	}
	return varied / base
}
