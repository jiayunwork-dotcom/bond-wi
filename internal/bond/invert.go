package bond

import "fmt"

func InvertWorkIndex(specificEnergy, feedUm, productUm float64) (float64, error) {
	denom := BondKernel(feedUm, productUm)
	if denom == 0 {
		return 0, fmt.Errorf("cannot invert Wi when feed and product sizes are equal")
	}
	return specificEnergy / denom, nil
}

func InvertFromKernel(specificEnergy, kernel float64) (float64, error) {
	if kernel == 0 {
		return 0, fmt.Errorf("cannot invert Wi: zero kernel")
	}
	return specificEnergy / kernel, nil
}

func KwhPerTonneToWorkIndex(kwhPerTonne, feedUm, productUm float64) (float64, error) {
	perShortTon := kwhPerTonne / 1.102311310924388
	return InvertWorkIndex(perShortTon, feedUm, productUm)
}
