package bond

type ScalingCheck struct {
	Label      string
	BaseWork   float64
	VariedWork float64
	Ratio      float64
}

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
	return overlayScaleScratch(checks)
}

func DoubleWorkIndex(workIndex, feedUm, productUm float64) float64 {
	return Work(2*workIndex, feedUm, productUm)
}

func QuarterProductWork(workIndex, feedUm, productUm float64) float64 {
	return Work(workIndex, feedUm, productUm/4)
}

func CoarserFeedWork(workIndex, feedUm, productUm float64) float64 {
	return Work(workIndex, 2*feedUm, productUm)
}

func ratio(varied, base float64) float64 {
	if base == 0 {
		return 0
	}
	return varied / base
}
