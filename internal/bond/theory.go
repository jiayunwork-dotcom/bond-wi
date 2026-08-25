package bond

type Theory int

const (
	TheoryBond Theory = iota
	TheoryRittinger
	TheoryKick
)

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

func All() []Theory {
	return []Theory{TheoryBond, TheoryRittinger, TheoryKick}
}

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
