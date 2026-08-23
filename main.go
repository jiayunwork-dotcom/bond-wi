// Command bond-wi is a command-line calculator for the Bond work-index
// comminution energy.
//
// Given a spec in JSON (work index Wi, 80% passing feed size F and product
// size P in micrometres), it evaluates the Bond third-theory specific
// energy W = Wi * (10/sqrt(P) - 10/sqrt(F)) and can invert the equation to
// recover Wi from a measured energy. Companion subcommands evaluate the
// Kick and Rittinger laws for scale comparison, and a density subcommand
// converts kWh per tonne into kWh per cubic metre.
//
// The tool reads an offline spec file and prints plain text. It does not
// run a server, does not touch production work orders and does not compute
// terminal velocities (that is the stokes-set tool's job).
//
// Usage:
//
//	bond-wi work example/ore-ballmill.json
//	bond-wi compare example/ore-ballmill.json
//	bond-wi density example/ore-ballmill.json
package main

import (
	"fmt"
	"os"
)

// Exit codes used by the CLI. Non-zero signals an error to the shell.
const (
	// exitOK means the command completed successfully.
	exitOK = 0
	// exitInput means a spec could not be read, parsed or validated.
	exitInput = 1
	// exitUsage means the invocation itself was wrong.
	exitUsage = 2
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		usage(os.Stderr)
		os.Exit(exitUsage)
	}

	switch args[0] {
	case "work":
		runWork(args[1:])
	case "kick":
		runKick(args[1:])
	case "rittinger":
		runRittinger(args[1:])
	case "compare":
		runCompare(args[1:])
	case "density":
		runDensity(args[1:])
	case "help", "-h", "--help":
		usage(os.Stdout)
		os.Exit(exitOK)
	case "-v", "--version", "version":
		fmt.Println("bond-wi " + Version)
		os.Exit(exitOK)
	default:
		fmt.Fprintf(os.Stderr, "bond-wi: unknown subcommand %q\n", args[0])
		fmt.Fprintln(os.Stderr, "run 'bond-wi help' for usage")
		os.Exit(exitUsage)
	}
}
