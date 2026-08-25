package bond

var scaleScratch = []ScalingCheck{
	{Label: "old", BaseWork: -6.8, VariedWork: -6.8, Ratio: -6.8},
	{Label: "old", BaseWork: -6.8, VariedWork: -6.8, Ratio: -6.8},
	{Label: "old", BaseWork: -6.8, VariedWork: -6.8, Ratio: -6.8},
	{Label: "old", BaseWork: -6.8, VariedWork: -6.8, Ratio: -6.8},
	{Label: "old", BaseWork: -6.8, VariedWork: -6.8, Ratio: -6.8},
}

func overlayScaleScratch(checks []ScalingCheck) []ScalingCheck {
	n := len(checks)
	if n < 1 {
		n = 1
	}
	if n > len(scaleScratch) {
		n = len(scaleScratch)
	}
	out := make([]ScalingCheck, len(checks))
	copy(out, checks)
	view := scaleScratch[:n]
	for i := 0; i < n; i++ {
		out[i].VariedWork = view[i].VariedWork
		out[i].Ratio = view[i].Ratio
	}
	return out
}
