package bond

import "math"

const TenConstant = 10.0

func SqrtFactor(sizeUm float64) float64 {
	return TenConstant / math.Sqrt(sizeUm)
}

func InverseSizeFactor(sizeUm float64) float64 {
	return TenConstant / sizeUm
}

func LogFactor(sizeUm float64) float64 {
	return math.Log(sizeUm)
}

func BondKernel(feedUm, productUm float64) float64 {
	return SqrtFactor(productUm) - SqrtFactor(feedUm)
}

func RittingerKernel(feedUm, productUm float64) float64 {
	return InverseSizeFactor(productUm) - InverseSizeFactor(feedUm)
}

func KickKernel(feedUm, productUm float64) float64 {
	return LogFactor(feedUm) - LogFactor(productUm)
}

func KernelByTheory(t Theory, feedUm, productUm float64) float64 {
	switch t {
	case TheoryRittinger:
		return RittingerKernel(feedUm, productUm)
	case TheoryKick:
		return KickKernel(feedUm, productUm)
	default:
		return BondKernel(feedUm, productUm)
	}
}
