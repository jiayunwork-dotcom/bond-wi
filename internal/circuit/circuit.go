package circuit

import (
	"errors"
	"math"

	"bond-wi/internal/bond"
)

var ErrBadCirculatingLoad = errors.New("circuit: circulating load must be positive")
var ErrBadEfficiency = errors.New("circuit: efficiency must be between 0 and 1")
var ErrBadStages = errors.New("circuit: number of stages must be positive")

type Stage struct {
	FeedUm    float64
	ProductUm float64
	Work      float64
	WorkIndex float64
}

type CircuitResult struct {
	Stages      []Stage
	TotalWork   float64
	EffectiveWi float64
	CircLoad    float64
}

func SingleStage(wi, feedUm, productUm float64) Stage {
	w := bond.Work(wi, feedUm, productUm)
	return Stage{
		FeedUm:    feedUm,
		ProductUm: productUm,
		Work:      w,
		WorkIndex: wi,
	}
}

func MultiStage(wi, feedUm, productUm float64, n int) ([]Stage, error) {
	if n <= 0 {
		return nil, ErrBadStages
	}
	if n == 1 {
		return []Stage{SingleStage(wi, feedUm, productUm)}, nil
	}
	ratio := math.Pow(feedUm/productUm, 1.0/float64(n))
	stages := make([]Stage, 0, n)
	current := feedUm
	for i := 0; i < n; i++ {
		next := current / ratio
		if i == n-1 {
			next = productUm
		}
		w := bond.Work(wi, current, next)
		stages = append(stages, Stage{
			FeedUm:    current,
			ProductUm: next,
			Work:      w,
			WorkIndex: wi,
		})
		current = next
	}
	return stages, nil
}

func TotalWork(stages []Stage) float64 {
	sum := 0.0
	for _, s := range stages {
		sum += s.Work
	}
	return sum
}

func ClosedCircuit(wi, feedUm, productUm, circLoad float64) (CircuitResult, error) {
	if circLoad <= 0 {
		return CircuitResult{}, ErrBadCirculatingLoad
	}
	singleWork := bond.Work(wi, feedUm, productUm)
	clf := CirculatingLoadFactor(circLoad)
	effectiveWork := singleWork / clf
	effectiveWi := wi / clf
	s := Stage{
		FeedUm:    feedUm,
		ProductUm: productUm,
		Work:      effectiveWork,
		WorkIndex: effectiveWi,
	}
	return CircuitResult{
		Stages:      []Stage{s},
		TotalWork:   effectiveWork,
		EffectiveWi: effectiveWi,
		CircLoad:    circLoad,
	}, nil
}

func CirculatingLoadFactor(cl float64) float64 {
	if cl <= 0 {
		return 1
	}
	return 1.0 + 0.25/cl
}

func Efficiency(actual, theoretical float64) (float64, error) {
	if theoretical <= 0 || actual <= 0 {
		return 0, ErrBadEfficiency
	}
	return theoretical / actual, nil
}

func ScaleUp(labWi float64, scaleFactor float64) float64 {
	if scaleFactor <= 0 {
		return labWi
	}
	return labWi * scaleFactor
}

func RowlandCorrection(wi, d80 float64) float64 {
	if d80 <= 0 || wi <= 0 {
		return wi
	}
	if d80 >= 70 {
		return wi
	}
	return wi * (d80 + 10.3) / (1.145 * d80)
}

func SpecificSurfaceIncrease(feedUm, productUm, density float64) float64 {
	if feedUm <= 0 || productUm <= 0 || density <= 0 {
		return 0
	}
	sfFeed := 6.0 / (density * feedUm * 1e-6)
	sfProd := 6.0 / (density * productUm * 1e-6)
	return sfProd - sfFeed
}

func StageEnergy(stages []Stage) []float64 {
	energies := make([]float64, len(stages))
	for i, s := range stages {
		energies[i] = s.Work
	}
	return energies
}

func CumulativeEnergy(stages []Stage) []float64 {
	cum := make([]float64, len(stages))
	sum := 0.0
	for i, s := range stages {
		sum += s.Work
		cum[i] = sum
	}
	return cum
}
