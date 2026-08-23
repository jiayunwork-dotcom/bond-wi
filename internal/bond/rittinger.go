package bond

// RittingerWork computes the specific energy predicted by Rittinger's first
// theory (surface hypothesis):
//
//	W = Wi * (10/P - 10/F)
//
// The Rittinger law claims the energy is proportional to the new surface
// area, i.e. to the difference of inverse sizes. Towards fine grinding it
// grows faster than the Bond sqrt law, and the tests assert that ordering.
func RittingerWork(workIndex, feedUm, productUm float64) float64 {
	return workIndex * RittingerKernel(feedUm, productUm)
}

// RittingerWorkFromKernel multiplies a precomputed Rittinger kernel by Wi.
func RittingerWorkFromKernel(workIndex, kernel float64) float64 {
	return workIndex * kernel
}

// SurfaceFactor is 10/P - 10/F expressed in mm^-1, a dimensionless-normalised
// view of the same quantity used by the report when printing inverse sizes.
func SurfaceFactor(feedUm, productUm float64) float64 {
	return RittingerKernel(feedUm, productUm)
}

// SurfaceGrowth is the ratio of the inverse-size terms, P/F, which shows how
// much of the energy goes into product surface creation.
func SurfaceGrowth(feedUm, productUm float64) float64 {
	if feedUm <= 0 {
		return 0
	}
	return productUm / feedUm
}
