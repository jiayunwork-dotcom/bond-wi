package main

import (
	"fmt"
	"io"
)

// usageText is the help message printed for "help", for an unknown
// subcommand, or when a subcommand is invoked without its argument.
const usageText = `bond-wi - Bond work-index comminution energy calculator

Given a spec in JSON (work index Wi, 80% passing feed size F and product
size P in micrometres), evaluate the Bond third-theory specific energy
  W = Wi * (10/sqrt(P) - 10/sqrt(F))   [kWh/short ton]
and optionally invert it to recover Wi from a measured energy.

Usage:
  bond-wi work <spec.json>        specific energy W (+ inverted Wi with --invert)
  bond-wi kick <spec.json>        Kick law comparison (ln(F/P))
  bond-wi rittinger <spec.json>   Rittinger law comparison (10/P - 10/F)
  bond-wi compare <spec.json>     all three theories side by side
  bond-wi density <spec.json>     kWh/tonne to kWh/m^3 via bulk density
  bond-wi help                    show this help
  bond-wi version                 print version

Options for work:
  --invert   also solve Wi from a measured W (spec field measured_w_kwh_per_st)

Example:
  bond-wi work example/ore-ballmill.json
  bond-wi work example/ore-ballmill.json --invert

Units:
  sizes in micrometres (spec grain_unit "mm" is converted to um);
  Wi and W in kWh per short ton; mass basis by default, volume basis only
  when the spec declares basis "volume" with density_t_per_m3.

Exit status:
  0 success
  1 the spec could not be read, parsed or validated
  2 bad invocation (unknown subcommand or missing argument)
`

// usage writes the help text to w.
func usage(w io.Writer) {
	fmt.Fprint(w, usageText)
}
