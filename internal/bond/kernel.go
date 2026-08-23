package bond

import "math"

// TenConstant is the empirical constant of the Bond equation when sizes are
// expressed in micrometres. Replacing the sqrt by a plain division (10/P,
// the Rittinger surface hypothesis) or by a logarithm (the Kick volume
// hypothesis) turns the third theory into the other two; the tests pin the
// sqrt behaviour so a 10/P mix-up cannot sneak through.
const TenConstant = 10.0

// SqrtFactor is the single-size building block 10/sqrt(x). All three
// theories are written on top of it (or its 10/x / ln variants) so the
// unit convention lives in exactly one place.
func SqrtFactor(sizeUm float64) float64 {
	return TenConstant / math.Sqrt(sizeUm)
}

// InverseSizeFactor is the Rittinger building block 10/x.
func InverseSizeFactor(sizeUm float64) float64 {
	return TenConstant / sizeUm
}

// LogFactor is the Kick building block ln(x).
func LogFactor(sizeUm float64) float64 {
	return math.Log(sizeUm)
}

// BondKernel is the size-reduction factor 10/sqrt(P) - 10/sqrt(F) of the
// third theory. Multiplying by Wi gives the specific energy.
func BondKernel(feedUm, productUm float64) float64 {
	return SqrtFactor(productUm) - SqrtFactor(feedUm)
}

// RittingerKernel is the surface-hypothesis factor 10/P - 10/F.
func RittingerKernel(feedUm, productUm float64) float64 {
	return InverseSizeFactor(productUm) - InverseSizeFactor(feedUm)
}

// KickKernel is the volume-hypothesis factor ln(F/P).
func KickKernel(feedUm, productUm float64) float64 {
	return LogFactor(feedUm) - LogFactor(productUm)
}

// KernelByTheory dispatches to the right size-reduction factor for a named
// theory. It lets the comparison report and the CLI share one switch.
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
