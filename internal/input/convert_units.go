package input

import "fmt"

// KwhPerShortTonToKwhPerTonneFactor is the exact factor from kWh per short
// ton (2000 lb) to kWh per metric tonne. One short ton equals 0.90718474 t,
// so dividing by 0.90718474 gives the inverse factor shown here.
const KwhPerShortTonToKwhPerTonneFactor = 1.102311310924388

// ShortTonToTonne converts a mass in short tons to metric tonnes.
func ShortTonToTonne(shortTons float64) float64 {
	return shortTons / (2000.0 / 2204.622621848776)
}

// KwhPerShortTonToKwhPerTonne converts a specific energy expressed per short
// ton into the same energy expressed per metric tonne.
func KwhPerShortTonToKwhPerTonne(kwhPerShortTon float64) float64 {
	return kwhPerShortTon * KwhPerShortTonToKwhPerTonneFactor
}

// KwhPerTonneToKwhPerCubicMeter converts a mass-basis specific energy into a
// volumetric specific energy using bulk density in tonnes per cubic metre.
// The formula is the chain rule W_vol = W_mass * density.
func KwhPerTonneToKwhPerCubicMeter(kwhPerTonne, densityTPerM3 float64) float64 {
	return kwhPerTonne * densityTPerM3
}

// DensityFactor is a small helper that returns the multiplier applied to a
// mass-basis energy to obtain a volume-basis energy. It exists so basis
// selection reads as one scalar instead of a scattered product.
func DensityFactor(densityTPerM3 float64) float64 {
	return densityTPerM3
}

// TonneToShortTon inverts ShortTonToTonne and is used by the density report
// when a spec provides Wi in kWh/t but the headline remains kWh/st.
func TonneToShortTon(tonnes float64) float64 {
	return tonnes / KwhPerShortTonToKwhPerTonneFactor
}

// FormatShortTonPerTonne renders the conversion factor for documentation and
// cross-check output.
func FormatShortTonPerTonne() string {
	return fmt.Sprintf("%.6f", KwhPerShortTonToKwhPerTonneFactor)
}
