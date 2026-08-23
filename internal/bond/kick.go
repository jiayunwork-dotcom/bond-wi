package bond

// KickWork computes the specific energy predicted by Kick's second theory
// (volume hypothesis):
//
//	W = Wi * ln(F/P)
//
// The Kick law treats the energy as proportional to the logarithm of the
// reduction ratio. It grows slowly towards fine grinding, which is why the
// third theory sits between Kick and Rittinger for typical mill feeds.
func KickWork(workIndex, feedUm, productUm float64) float64 {
	return workIndex * KickKernel(feedUm, productUm)
}

// KickWorkFromKernel multiplies a precomputed Kick kernel by the work index.
func KickWorkFromKernel(workIndex, kernel float64) float64 {
	return workIndex * kernel
}

// KickReductionRatio exposes F/P for the Kick report without threading the
// ratio through the kernel.
func KickReductionRatio(feedUm, productUm float64) float64 {
	return ReductionRatio(feedUm, productUm)
}

// KickLogReduction is ln(F/P), the argument whose scale the Kick law works
// on; it is shown in the report so users can eyeball the growth regime.
func KickLogReduction(feedUm, productUm float64) float64 {
	return KickKernel(feedUm, productUm)
}
