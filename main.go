package main

import (
	"fmt"
	"os"

	"bond-wi/internal/server"
)

const (
	exitOK    = 0
	exitInput = 1
	exitUsage = 2
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		usage(os.Stderr)
		os.Exit(exitUsage)
	}

	switch args[0] {
	case "serve":
		addr := ":8080"
		if len(args) > 1 {
			addr = args[1]
		}
		fmt.Fprintf(os.Stderr, "bond-wi: listening on %s\n", addr)
		srv := server.New(addr)
		if err := srv.ListenAndServe(); err != nil {
			fmt.Fprintf(os.Stderr, "bond-wi: %v\n", err)
			os.Exit(exitInput)
		}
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
