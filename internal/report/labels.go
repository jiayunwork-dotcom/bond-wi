// Package report renders plain-text reports for the bond-wi CLI. Every
// render function takes a small value struct and returns a string, so the
// CLI stays a thin dispatcher and the formatting logic is unit-testable.
package report

// Unit labels used across reports. They are constants so the render code
// never repeats a unit string with a typo.
const (
	UnitKwhPerSt      = "kWh/short ton"
	UnitKwhPerT       = "kWh/tonne"
	UnitKwhPerM3      = "kWh/m^3"
	UnitMicron        = "um"
	UnitMilli         = "mm"
	UnitTonPerM3      = "t/m^3"
	UnitDimensionless = "-"
)

// Titles shared by the report headers.
const (
	TitleWork    = "Bond third theory - specific energy"
	TitleInvert  = "Bond third theory - inverted work index"
	TitleCompare = "Comminution energy theories - comparison"
	TitleDensity = "Bond specific energy - density conversion"
	TitleScaling = "Scaling cross-checks (single-input perturbation)"
	TitleSummary = "Summary"
)
