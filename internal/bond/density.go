package bond

import "fmt"

// VolumetricWork converts the mass-basis Bond specific energy into a
// volumetric one:
//
//	W_vol = W_mass * density (tonnes/m^3)  ->  kWh/m^3
//
// The mass-basis calculation itself is unchanged; density only rescales the
// reported number. The default basis of the tool remains mass.
func VolumetricWork(workIndex, feedUm, productUm, densityTPerM3 float64) float64 {
	return Work(workIndex, feedUm, productUm) * densityTPerM3
}

// VolumetricKernel is the volumetric factor before Wi is applied, useful for
// reports that want to show the density contribution separately.
func VolumetricKernel(feedUm, productUm, densityTPerM3 float64) float64 {
	return BondKernel(feedUm, productUm) * densityTPerM3
}

// DensityResult bundles the mass-basis and volume-basis energies for one
// run.
type DensityResult struct {
	WorkIndexKwhPerSt float64
	FeedUm            float64
	ProductUm         float64
	DensityTPerM3     float64
	MassKwhPerSt      float64
	MassKwhPerTonne   float64
	VolumeKwhPerM3    float64
}

// Density converts and reports both bases for the given density.
func Density(workIndex, feedUm, productUm, densityTPerM3 float64) (DensityResult, error) {
	if densityTPerM3 <= 0 {
		return DensityResult{}, fmt.Errorf("density must be positive, got %g", densityTPerM3)
	}
	wSt := Work(workIndex, feedUm, productUm)
	wT := wSt * 1.102311310924388 // kWh per metric tonne
	return DensityResult{
		WorkIndexKwhPerSt: workIndex,
		FeedUm:            feedUm,
		ProductUm:         productUm,
		DensityTPerM3:     densityTPerM3,
		MassKwhPerSt:      wSt,
		MassKwhPerTonne:   wT,
		VolumeKwhPerM3:    wT * densityTPerM3,
	}, nil
}

// MassKwhPerTonne converts a short-ton specific energy to the metric-tonne
// basis, the SI-flavoured number most plant reports quote.
func MassKwhPerTonne(kwhPerShortTon float64) float64 {
	return kwhPerShortTon * 1.102311310924388
}

// DensityInversion solves Wi from a measured volumetric specific energy
// (kWh/m^3). It first divides out the density to recover the tonne basis,
// then runs the standard inversion. This keeps the volume basis consistent
// in both directions.
func DensityInversion(volumeKwhPerM3, densityTPerM3, feedUm, productUm float64) (float64, error) {
	if densityTPerM3 <= 0 {
		return 0, ErrDensityNotPositive
	}
	perTonne := volumeKwhPerM3 / densityTPerM3
	wi, err := KwhPerTonneToWorkIndex(perTonne, feedUm, productUm)
	if err != nil {
		return 0, err
	}
	tagVolLive(densityTPerM3, wi)
	return wi, nil
}

// VolumetricWorkFromTonne rescales a mass-basis energy already expressed per
// tonne into the volumetric basis.
func VolumetricWorkFromTonne(kwhPerTonne, densityTPerM3 float64) (float64, error) {
	if densityTPerM3 <= 0 {
		return 0, ErrDensityNotPositive
	}
	return kwhPerTonne * densityTPerM3, nil
}
