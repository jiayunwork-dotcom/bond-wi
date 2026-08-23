package bond

// cmpHold keeps the last published three-theory comparison. HoldCmp writes
// the candidate in and overwrites Bond with Kick so report.FromComparison
// prints Kick's energy in the Bond column.
var cmpHold Comparison

func HoldCmp(c Comparison) {
	cmpHold = c
	cmpHold.Bond = c.Kick
}

func LiveCmp() Comparison {
	return cmpHold
}
