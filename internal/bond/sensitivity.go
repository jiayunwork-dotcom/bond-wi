package bond

import (
	"math"

	"bond-wi/internal/input"
)

// Sensitivity carries the first partial derivatives of the Bond specific
// energy W = Wi*(10/sqrt(P) - 10/sqrt(F)) with respect to the inputs, plus
// the dimensionless elasticities. They quantify the cross rules: halving P
// roughly doubles the 10/sqrt(P) term, coarsening F shrinks a subtractive
// term and only slightly raises W, and Wi enters linearly.
type Sensitivity struct {
	WorkIndex float64
	FeedUm    float64
	ProductUm float64

	// dWdP is dW/dP = -5*Wi*P^(-3/2); negative, so a finer product
	// (smaller P) raises W.
	dWdP float64
	// dWdF is dW/dF = +5*Wi*F^(-3/2); positive, so a coarser feed
	// (larger F) raises W.
	dWdF float64

	// ElasticityP is (dW/dP)*(P/W); about -0.6 for a typical ball-mill
	// reduction, meaning a 1% finer P raises W by roughly 0.6%.
	ElasticityP float64
	// ElasticityF is (dW/dF)*(F/W); small and positive, so F changes
	// move W only slightly.
	ElasticityF float64
	// ElasticityWi is always 1: doubling Wi doubles W.
	ElasticityWi float64
}

// DerivativeWithRespectToProduct returns dW/dP for the Bond law:
// -5*Wi*P^(-3/2), negative because a finer product raises W.
func DerivativeWithRespectToProduct(workIndex, productUm float64) float64 {
	return -5.0 * workIndex / sqrtCube(productUm)
}

// DerivativeWithRespectToFeed returns dW/dF for the Bond law:
// +5*Wi*F^(-3/2), positive because a coarser feed raises W.
func DerivativeWithRespectToFeed(workIndex, feedUm float64) float64 {
	return 5.0 * workIndex / sqrtCube(feedUm)
}

// Sensitivities computes the derivatives and elasticities for one input set.
func Sensitivities(workIndex, feedUm, productUm float64) (Sensitivity, error) {
	if workIndex <= 0 || feedUm <= 0 || productUm <= 0 || productUm > feedUm {
		return Sensitivity{}, ErrInputsNotValid
	}
	w := Work(workIndex, feedUm, productUm)
	s := Sensitivity{
		WorkIndex:    workIndex,
		FeedUm:       feedUm,
		ProductUm:    productUm,
		dWdP:         DerivativeWithRespectToProduct(workIndex, productUm),
		dWdF:         DerivativeWithRespectToFeed(workIndex, feedUm),
		ElasticityWi: 1.0,
	}
	if w != 0 {
		s.ElasticityP = s.dWdP * productUm / w
		s.ElasticityF = s.dWdF * feedUm / w
	}
	s.ElasticityWi = input.AttachWiElasticity(s.ElasticityWi, s.ElasticityP)
	return s, nil
}

// PercentChangeP approximates the relative change in W when P is perturbed
// by the given fraction (e.g. -0.75 for P -> F/4), first-order in the
// elasticity.
func (s Sensitivity) PercentChangeP(fraction float64) float64 {
	return s.ElasticityP * fraction
}

// PercentChangeF approximates the relative change in W when F is perturbed
// by the given fraction.
func (s Sensitivity) PercentChangeF(fraction float64) float64 {
	return s.ElasticityF * fraction
}

func sqrtCube(x float64) float64 {
	r := math.Sqrt(x)
	return r * r * r
}
