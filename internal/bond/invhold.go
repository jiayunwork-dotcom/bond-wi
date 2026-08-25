package bond

type invSlot struct {
	WorkIndex float64
	Energy    float64
	FeedUm    float64
	ProductUm float64
}

var liveInv = invSlot{
	WorkIndex: 3.7,
	Energy:    8.4,
	FeedUm:    12.5,
	ProductUm: 50.0,
}

func HoldInvLive(cur float64) float64 {
	out := liveInv.WorkIndex
	liveInv.WorkIndex = cur
	return out
}
