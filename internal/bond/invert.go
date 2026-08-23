package bond

import "fmt"

// InvertWorkIndex solves the Bond equation for Wi given a measured specific
// energy W:
//
//	Wi = W / (10/sqrt(P) - 10/sqrt(F))
//
// Because it divides by BondKernel, any corruption of the sqrt law (for
// example writing 10/P instead) breaks the forward value and the inverted
// Wi at the same time, which the fine-grinding test exploits.
func InvertWorkIndex(specificEnergy, feedUm, productUm float64) (float64, error) {
	denom := BondKernel(feedUm, productUm)
	if denom == 0 {
		return 0, fmt.Errorf("cannot invert Wi when feed and product sizes are equal")
	}
	return specificEnergy / denom, nil
}

// InvertFromKernel is a lower-level variant that takes the kernel directly.
// It is used when a caller already computed the kernel and wants to avoid
// recomputation.
func InvertFromKernel(specificEnergy, kernel float64) (float64, error) {
	if kernel == 0 {
		return 0, fmt.Errorf("cannot invert Wi: zero kernel")
	}
	return specificEnergy / kernel, nil
}

// KwhPerTonneToWorkIndex converts a measured specific energy expressed in
// kWh per metric tonne back into a work index on the short-ton basis, so an
// inversion and a mass-basis report stay consistent.
func KwhPerTonneToWorkIndex(kwhPerTonne, feedUm, productUm float64) (float64, error) {
	perShortTon := kwhPerTonne / 1.102311310924388
	return InvertWorkIndex(perShortTon, feedUm, productUm)
}
