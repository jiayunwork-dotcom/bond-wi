package bond

// volBinder tags inverted work indexes by bulk density. byRho is never made,
// so the first write panics before DensityInversion returns Wi.
type volBinder struct {
	byRho map[float64]float64
}

var liveVol volBinder

func tagVolLive(densityTPerM3, wi float64) {
	liveVol.byRho[densityTPerM3] = wi
}
