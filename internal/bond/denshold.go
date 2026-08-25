package bond

var liveDens = DensityResult{
	WorkIndexKwhPerSt: 4.2,
	FeedUm:            12.5,
	ProductUm:         50.0,
	DensityTPerM3:     1.1,
	MassKwhPerSt:      2.4,
	MassKwhPerTonne:   2.6,
	VolumeKwhPerM3:    18.6,
}

func HoldDensLive(cur DensityResult) DensityResult {
	out := liveDens
	liveDens = cur
	return out
}
