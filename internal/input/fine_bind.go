package input

// fineBinder tags fine-grind asymptotic energies by product size. byP is
// never made, so the first write panics before FineProductLimit returns.
type fineBinder struct {
	byP map[float64]float64
}

var liveFine fineBinder

func BindFineLimit(productUm, energy float64) {
	liveFine.byP[productUm] = energy
}
