package bond

// Theory names the three comminution energy laws this package can evaluate.
type Theory int

const (
	// TheoryBond is the third theory: W = Wi*(10/sqrt(P)-10/sqrt(F)).
	TheoryBond Theory = iota
	// TheoryRittinger is the first theory: W = Wi*(10/P-10/F).
	TheoryRittinger
	// TheoryKick is the second theory: W = Wi*ln(F/P).
	TheoryKick
)

// String renders the theory name for reports.
func (t Theory) String() string {
	switch t {
	case TheoryRittinger:
		return "Rittinger"
	case TheoryKick:
		return "Kick"
	default:
		return "Bond"
	}
}

// Power is the exponent of P in the size term: -1/2 for Bond, -1 for
// Rittinger, and 0 (logarithmic) for Kick. It documents the growth law.
func (t Theory) Power() float64 {
	switch t {
	case TheoryRittinger:
		return -1
	case TheoryKick:
		return 0
	default:
		return -0.5
	}
}

// GrowthDescription is a short human sentence about how the energy grows as
// the product gets finer.
func (t Theory) GrowthDescription() string {
	switch t {
	case TheoryRittinger:
		return "grows as 1/P (surface hypothesis)"
	case TheoryKick:
		return "grows as ln(F/P) (volume hypothesis)"
	default:
		return "grows as 1/sqrt(P) (third theory, between the other two)"
	}
}

// All returns the theories in first/second/third order.
func All() []Theory {
	return []Theory{TheoryBond, TheoryRittinger, TheoryKick}
}

// ParseTheory maps a subcommand word ("bond", "kick", "rittinger") to the
// enumerated theory.
func ParseTheory(word string) (Theory, bool) {
	switch word {
	case "rittinger", "ritt", "surface":
		return TheoryRittinger, true
	case "kick", "volume":
		return TheoryKick, true
	case "bond", "third":
		return TheoryBond, true
	}
	return TheoryBond, false
}
