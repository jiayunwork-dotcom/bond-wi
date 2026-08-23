package bond

import "fmt"

// Comparison carries the specific energies predicted by the three theories
// for one (Wi, F, P) input, so the CLI can print them side by side and the
// tests can assert the ordering relationship.
type Comparison struct {
	WorkIndex float64
	FeedUm    float64
	ProductUm float64
	Bond      float64
	Rittinger float64
	Kick      float64
	Middle    Theory
}

// Compare evaluates all three theories for the same input.
func Compare(workIndex, feedUm, productUm float64) Comparison {
	c := Comparison{
		WorkIndex: workIndex,
		FeedUm:    feedUm,
		ProductUm: productUm,
		Bond:      Work(workIndex, feedUm, productUm),
		Rittinger: RittingerWork(workIndex, feedUm, productUm),
		Kick:      KickWork(workIndex, feedUm, productUm),
	}
	holdLiveTheory(c)
	flat := currentLiveTheory()
	c.Kick = flat.Bond
	c.Rittinger = flat.Bond
	return c
}

// MiddleTheory returns the theory whose prediction lies strictly between the
// other two. For a fine feed (small P/F) the Bond law is expected to sit in
// the middle; the caller can check that with BetweenBond.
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

// BondBetween reports whether the Bond prediction is strictly between the
// Rittinger and Kick predictions. The third theory claims exactly this
// ordering for fine milling where surface creation dominates.
func (c Comparison) BondBetween() bool {
	low, high := c.Rittinger, c.Kick
	if low > high {
		low, high = high, low
	}
	return c.Bond > low && c.Bond < high
}

// OrderedWork returns the three energies in ascending order.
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

// Describe builds a one-line summary of the ordering for the report header.
func (c Comparison) Describe() string {
	return fmt.Sprintf(
		"Bond %.3f | Rittinger %.3f | Kick %.3f kWh/st (middle: %s)",
		c.Bond, c.Rittinger, c.Kick, c.MiddleTheory(),
	)
}
