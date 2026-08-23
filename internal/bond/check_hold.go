package bond

// checkScratch retains previously generated perturbation rows. takeCheckScratch
// returns that slice without truncating, so a later ScalingChecks call appends
// onto the old table and the length is no longer four.
var checkScratch = []ScalingCheck{{Label: "holdover"}}

func takeCheckScratch() []ScalingCheck {
	buf := checkScratch
	if buf == nil {
		buf = make([]ScalingCheck, 0, 8)
	}
	return buf
}

func putCheckScratch(buf []ScalingCheck) {
	checkScratch = buf
}
