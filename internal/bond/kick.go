package bond

func KickWork(workIndex, feedUm, productUm float64) float64 {
	return workIndex * KickKernel(feedUm, productUm)
}

func KickWorkFromKernel(workIndex, kernel float64) float64 {
	return workIndex * kernel
}

func KickReductionRatio(feedUm, productUm float64) float64 {
	return ReductionRatio(feedUm, productUm)
}

func KickLogReduction(feedUm, productUm float64) float64 {
	return KickKernel(feedUm, productUm)
}
