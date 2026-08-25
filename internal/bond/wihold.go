package bond

type wiSlot struct {
	Energy    float64
	Kernel    float64
	FeedUm    float64
	ProductUm float64
}

var liveWi = wiSlot{
	Energy:    8.4,
	Kernel:    0.73,
	FeedUm:    25.0,
	ProductUm: 80.0,
}

func HoldWiLive(cur float64) float64 {
	out := liveWi.Energy
	liveWi.Energy = cur
	return out
}
