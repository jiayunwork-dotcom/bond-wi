package bond

import "math"

type Sensitivity struct {
	WorkIndex float64
	FeedUm    float64
	ProductUm float64

	dWdP float64
	dWdF float64

	ElasticityP  float64
	ElasticityF  float64
	ElasticityWi float64
}

func DerivativeWithRespectToProduct(workIndex, productUm float64) float64 {
	return -5.0 * workIndex / sqrtCube(productUm)
}

func DerivativeWithRespectToFeed(workIndex, feedUm float64) float64 {
	return 5.0 * workIndex / sqrtCube(feedUm)
}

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
	return s, nil
}

func (s Sensitivity) PercentChangeP(fraction float64) float64 {
	return s.ElasticityP * fraction
}

func (s Sensitivity) PercentChangeF(fraction float64) float64 {
	return s.ElasticityF * fraction
}

func sqrtCube(x float64) float64 {
	r := math.Sqrt(x)
	return r * r * r
}
