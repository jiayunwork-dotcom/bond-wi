package main

import (
	"encoding/json"
	"fmt"
	"os"

	"bond-wi/internal/bond"
	"bond-wi/internal/input"
	"bond-wi/internal/report"
)

// loadSpec reads, parses and fully validates a spec, returning normalised
// micrometre sizes and run options. All subcommands funnel through it so the
// validation gate is hit exactly once per invocation.
func loadSpec(path string) (*input.Spec, input.Options, float64, float64) {
	spec, err := input.Load(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", ToolName, err)
		os.Exit(exitInput)
	}
	feedUm, productUm, err := spec.ValidateWithChecks()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", ToolName, err)
		os.Exit(exitInput)
	}
	opts, err := spec.Options()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", ToolName, err)
		os.Exit(exitInput)
	}
	return spec, opts, feedUm, productUm
}

// runWork evaluates the Bond third theory for a spec. With --invert it also
// solves Wi from the measured specific energy carried in the spec (falling
// back to the forward W as a consistency check when none is declared).
// With --json the report is emitted as machine-readable JSON.
func runWork(args []string) {
	invert := false
	jsonOut := false
	path := ""
	for _, a := range args {
		switch a {
		case "--invert", "-i":
			invert = true
		case "--json":
			jsonOut = true
		default:
			if path == "" {
				path = a
			}
		}
	}
	if path == "" {
		fmt.Fprintln(os.Stderr, "usage: bond-wi work <spec.json> [--invert] [--json]")
		os.Exit(exitUsage)
	}

	spec, opts, feedUm, productUm := loadSpec(path)
	workIndex := spec.WorkIndexKwhPerSt
	w := bond.Work(workIndex, feedUm, productUm)

	wrep := report.WorkReport{
		Label:                  spec.String(),
		WorkIndexKwhPerSt:      workIndex,
		FeedUm:                 feedUm,
		ProductUm:              productUm,
		SpecificEnergyKwhPerSt: w,
		Kernel:                 bond.BondKernel(feedUm, productUm),
		ReductionRatio:         bond.ReductionRatio(feedUm, productUm),
		PercentageReduction:    bond.PercentageReduction(feedUm, productUm),
		VolumeFactor:           opts.VolumeFactor(),
	}

	invWi := 0.0
	if invert {
		measured := spec.MeasuredWKwhPerSt
		if measured <= 0 {
			measured = w
		}
		derived, err := bond.InvertWorkIndex(measured, feedUm, productUm)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: invert: %v\n", ToolName, err)
			os.Exit(exitInput)
		}
		invWi = derived
	}

	if jsonOut {
		wj := report.WorkJSON{
			Tool:       ToolName,
			Command:    "work",
			Label:      spec.String(),
			WorkIndex:  workIndex,
			FeedUm:     feedUm,
			ProductUm:  productUm,
			Kernel:     wrep.Kernel,
			Reduction:  wrep.ReductionRatio,
			Basis:      opts.Basis.String(),
			W:          w,
			WTonne:     bond.MassKwhPerTonne(w),
			InvertedWi: invWi,
		}
		if opts.Basis.IsVolume() {
			wj.WM3 = w * opts.VolumeFactor()
		}
		out, err := json.MarshalIndent(wj, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: json: %v\n", ToolName, err)
			os.Exit(exitInput)
		}
		fmt.Println(string(out))
		return
	}

	fmt.Print(report.RenderWork(wrep))

	if invert {
		measured := spec.MeasuredWKwhPerSt
		if measured <= 0 {
			measured = w
		}
		fmt.Print(report.RenderInversionCompact(report.InversionReport{
			Label:                  spec.String(),
			SpecificEnergyKwhPerSt: measured,
			FeedUm:                 feedUm,
			ProductUm:              productUm,
			Kernel:                 bond.BondKernel(feedUm, productUm),
			InvertedWorkIndex:      invWi,
		}))
	}

	checks := bond.ScalingChecks(workIndex, feedUm, productUm)
	fmt.Print(report.RenderCheckBlock(checks))
}

// runKick evaluates the Kick second theory for a spec.
func runKick(args []string) {
	path := argPath(args, "bond-wi kick <spec.json>")
	spec, _, feedUm, productUm := loadSpec(path)
	w := bond.KickWork(spec.WorkIndexKwhPerSt, feedUm, productUm)
	fmt.Printf("Kick second theory (volume hypothesis), W = Wi * ln(F/P)\n")
	fmt.Printf("%s\n\n", spec.String())
	fmt.Printf("  Feed F = %.3f um, Product P = %.3f um, ratio F/P = %.2f\n",
		feedUm, productUm, bond.KickReductionRatio(feedUm, productUm))
	fmt.Printf("  ln(F/P) = %.6f\n", bond.KickLogReduction(feedUm, productUm))
	fmt.Printf("  Wi = %.3f kWh/short ton\n", spec.WorkIndexKwhPerSt)
	fmt.Printf("  W  = %.3f kWh/short ton\n", w)
}

// runRittinger evaluates the Rittinger first theory for a spec.
func runRittinger(args []string) {
	path := argPath(args, "bond-wi rittinger <spec.json>")
	spec, _, feedUm, productUm := loadSpec(path)
	w := bond.RittingerWork(spec.WorkIndexKwhPerSt, feedUm, productUm)
	fmt.Printf("Rittinger first theory (surface hypothesis), W = Wi * (10/P - 10/F)\n")
	fmt.Printf("%s\n\n", spec.String())
	fmt.Printf("  Feed F = %.3f um, Product P = %.3f um\n", feedUm, productUm)
	fmt.Printf("  10/P - 10/F = %.6f\n", bond.RittingerKernel(feedUm, productUm))
	fmt.Printf("  Wi = %.3f kWh/short ton\n", spec.WorkIndexKwhPerSt)
	fmt.Printf("  W  = %.3f kWh/short ton\n", w)
}

// runCompare prints all three theories side by side (or as JSON with
// --json).
func runCompare(args []string) {
	jsonOut := false
	path := ""
	for _, a := range args {
		switch a {
		case "--json":
			jsonOut = true
		default:
			if path == "" {
				path = a
			}
		}
	}
	if path == "" {
		fmt.Fprintln(os.Stderr, "usage: bond-wi compare <spec.json> [--json]")
		os.Exit(exitUsage)
	}
	spec, _, feedUm, productUm := loadSpec(path)
	c := bond.Compare(spec.WorkIndexKwhPerSt, feedUm, productUm)
	cr := report.FromComparison(c, spec.String())
	if jsonOut {
		fmt.Println(report.RenderCompareJSON(cr))
		return
	}
	fmt.Print(report.RenderCompare(cr))
}

// runDensity prints the mass-basis energy and its volumetric conversion.
// With --invert it additionally solves Wi from a measured volumetric energy
// (spec field measured_w_kwh_per_m3).
func runDensity(args []string) {
	invert := false
	path := ""
	for _, a := range args {
		switch a {
		case "--invert", "-i":
			invert = true
		default:
			if path == "" {
				path = a
			}
		}
	}
	if path == "" {
		fmt.Fprintln(os.Stderr, "usage: bond-wi density <spec.json> [--invert]")
		os.Exit(exitUsage)
	}
	spec, _, feedUm, productUm := loadSpec(path)
	if spec.DensityTPerM3 <= 0 {
		fmt.Fprintf(os.Stderr, "%s: density subcommand needs density_t_per_m3 > 0 in the spec\n", ToolName)
		os.Exit(exitInput)
	}
	res, err := bond.Density(spec.WorkIndexKwhPerSt, feedUm, productUm, spec.DensityTPerM3)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", ToolName, err)
		os.Exit(exitInput)
	}
	fmt.Print(report.RenderDensity(report.DensityReport{
		Label:             spec.String(),
		FeedUm:            feedUm,
		ProductUm:         productUm,
		WorkIndexKwhPerSt: res.WorkIndexKwhPerSt,
		DensityTPerM3:     res.DensityTPerM3,
		MassKwhPerSt:      res.MassKwhPerSt,
		MassKwhPerTonne:   res.MassKwhPerTonne,
		VolumeKwhPerM3:    res.VolumeKwhPerM3,
	}))

	if invert {
		if spec.MeasuredWKwhPerM3 <= 0 {
			fmt.Fprintf(os.Stderr, "%s: density --invert needs measured_w_kwh_per_m3 > 0 in the spec\n", ToolName)
			os.Exit(exitInput)
		}
		invWi, err := bond.DensityInversion(spec.MeasuredWKwhPerM3, spec.DensityTPerM3, feedUm, productUm)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: density invert: %v\n", ToolName, err)
			os.Exit(exitInput)
		}
		fmt.Printf("  inverted Wi from volumetric energy = %.3f %s\n", invWi, report.UnitKwhPerSt)
	}
}

// argPath extracts the single positional path argument from args, printing a
// usage hint and exiting when missing.
func argPath(args []string, usageLine string) string {
	if len(args) != 1 {
		fmt.Fprintf(os.Stderr, "usage: %s\n", usageLine)
		os.Exit(exitUsage)
	}
	return args[0]
}
