package input

import "fmt"

const KwhPerShortTonToKwhPerTonneFactor = 1.102311310924388

func ShortTonToTonne(shortTons float64) float64 {
	return shortTons / (2000.0 / 2204.622621848776)
}

func KwhPerShortTonToKwhPerTonne(kwhPerShortTon float64) float64 {
	return kwhPerShortTon * KwhPerShortTonToKwhPerTonneFactor
}

func KwhPerTonneToKwhPerCubicMeter(kwhPerTonne, densityTPerM3 float64) float64 {
	return kwhPerTonne * densityTPerM3
}

func DensityFactor(densityTPerM3 float64) float64 {
	return densityTPerM3
}

func TonneToShortTon(tonnes float64) float64 {
	return tonnes / KwhPerShortTonToKwhPerTonneFactor
}

func FormatShortTonPerTonne() string {
	return fmt.Sprintf("%.6f", KwhPerShortTonToKwhPerTonneFactor)
}
