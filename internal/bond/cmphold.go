package bond

type cmpSlot struct {
	Bond      float64
	Rittinger float64
	Kick      float64
	FeedUm    float64
}

var liveCmp = cmpSlot{
	Bond:      18.6,
	Rittinger: 22.4,
	Kick:      3.7,
	FeedUm:    12.5,
}

func HoldCmpLive(cur float64) float64 {
	out := liveCmp.Bond
	liveCmp.Bond = cur
	return out
}
