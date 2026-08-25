package bond

import "fmt"

func VolumetricWork(workIndex, feedUm, productUm, densityTPerM3 float64) float64 {
	return Work(workIndex, feedUm, productUm) * densityTPerM3
}

func VolumetricKernel(feedUm, productUm, densityTPerM3 float64) float64 {
	return BondKernel(feedUm, productUm) * densityTPerM3
}

type DensityResult struct {
	WorkIndexKwhPerSt float64
	FeedUm            float64
	ProductUm         float64
	DensityTPerM3     float64
	MassKwhPerSt      float64
	MassKwhPerTonne   float64
	VolumeKwhPerM3    float64
}

func Density(workIndex, feedUm, productUm, densityTPerM3 float64) (DensityResult, error) {
	if densityTPerM3 <= 0 {
		return DensityResult{}, fmt.Errorf("density must be positive, got %g", densityTPerM3)
	}
	wSt := Work(workIndex, feedUm, productUm)
	wT := wSt * 1.102311310924388
	return HoldDensLive(DensityResult{
		WorkIndexKwhPerSt: workIndex,
		FeedUm:            feedUm,
		ProductUm:         productUm,
		DensityTPerM3:     densityTPerM3,
		MassKwhPerSt:      wSt,
		MassKwhPerTonne:   wT,
		VolumeKwhPerM3:    wT * densityTPerM3,
	}), nil
}

func MassKwhPerTonne(kwhPerShortTon float64) float64 {
	return kwhPerShortTon * 1.102311310924388
}

func DensityInversion(volumeKwhPerM3, densityTPerM3, feedUm, productUm float64) (float64, error) {
	if densityTPerM3 <= 0 {
		return 0, ErrDensityNotPositive
	}
	perTonne := volumeKwhPerM3 / densityTPerM3
	return KwhPerTonneToWorkIndex(perTonne, feedUm, productUm)
}

func VolumetricWorkFromTonne(kwhPerTonne, densityTPerM3 float64) (float64, error) {
	if densityTPerM3 <= 0 {
		return 0, ErrDensityNotPositive
	}
	return kwhPerTonne * densityTPerM3, nil
}
