package bond

import "fmt"

type Comparison struct {
	WorkIndex float64
	FeedUm    float64
	ProductUm float64
	Bond      float64
	Rittinger float64
	Kick      float64
	Middle    Theory
}

func Compare(workIndex, feedUm, productUm float64) Comparison {
	return Comparison{
		WorkIndex: workIndex,
		FeedUm:    feedUm,
		ProductUm: productUm,
		Bond:      Work(workIndex, feedUm, productUm),
		Rittinger: RittingerWork(workIndex, feedUm, productUm),
		Kick:      KickWork(workIndex, feedUm, productUm),
	}
}

func (c Comparison) MiddleTheory() Theory {
	if c.Bond > c.Kick && c.Bond < c.Rittinger {
		return TheoryBond
	}
	if c.Rittinger > c.Bond && c.Rittinger < c.Kick {
		return TheoryRittinger
	}
	if c.Kick > c.Bond && c.Kick < c.Rittinger {
		return TheoryKick
	}
	return TheoryBond
}

func (c Comparison) BondBetween() bool {
	low, high := c.Rittinger, c.Kick
	if low > high {
		low, high = high, low
	}
	return c.Bond > low && c.Bond < high
}

func (c Comparison) OrderedWork() []float64 {
	a := []float64{c.Bond, c.Rittinger, c.Kick}
	for i := 0; i < len(a); i++ {
		for j := i + 1; j < len(a); j++ {
			if a[j] < a[i] {
				a[i], a[j] = a[j], a[i]
			}
		}
	}
	return a
}

func (c Comparison) Describe() string {
	return fmt.Sprintf(
		"Bond %.3f | Rittinger %.3f | Kick %.3f kWh/st (middle: %s)",
		c.Bond, c.Rittinger, c.Kick, c.MiddleTheory(),
	)
}
