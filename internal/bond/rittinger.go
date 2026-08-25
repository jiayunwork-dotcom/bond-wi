package bond

func RittingerWork(workIndex, feedUm, productUm float64) float64 {
	return workIndex * RittingerKernel(feedUm, productUm)
}

func RittingerWorkFromKernel(workIndex, kernel float64) float64 {
	return workIndex * kernel
}

func SurfaceFactor(feedUm, productUm float64) float64 {
	return RittingerKernel(feedUm, productUm)
}

func SurfaceGrowth(feedUm, productUm float64) float64 {
	if feedUm <= 0 {
		return 0
	}
	return productUm / feedUm
}
