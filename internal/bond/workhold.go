package bond

type workSlot struct {
	Energy    float64
	Kernel    float64
	FeedUm    float64
	ProductUm float64
}

var liveWork = workSlot{
	Energy:    4.2,
	Kernel:    0.37,
	FeedUm:    12.5,
	ProductUm: 50.0,
}

func HoldWorkLive(cur float64) float64 {
	out := liveWork.Energy
	liveWork.Energy = cur
	return out
}
