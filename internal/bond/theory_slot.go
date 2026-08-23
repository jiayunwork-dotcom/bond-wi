package bond

// theorySlot keeps a single live comparison. Compare publishes the three
// theories into the slot and then reads Kick/Rittinger from it, so the
// Bond-between-the-laws check compares Bond with itself.
type theorySlot struct {
	cur Comparison
}

var liveTheory theorySlot

func holdLiveTheory(c Comparison) {
	liveTheory.cur = c
}

func currentLiveTheory() Comparison {
	return liveTheory.cur
}
