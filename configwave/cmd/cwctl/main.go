// Package main is the entry point for the cwctl CLI tool.
//
// cwctl is the operator's command-line interface for managing ConfigWave.
// It communicates with the control plane via gRPC to manage configs,
// monitor agents, and control the distribution engine.
//
// This is a placeholder that will be fully implemented in Phase 5.
package main

import (
	"fmt"
	"os"
)

// Version is set at build time via ldflags.
var Version = "dev"

func main() {
	fmt.Fprintf(os.Stderr, "cwctl %s — ConfigWave CLI\n", Version)
	fmt.Fprintln(os.Stderr, "CLI implementation coming in Phase 5.")
	fmt.Fprintln(os.Stderr, "Planned commands:")
	fmt.Fprintln(os.Stderr, "  cwctl config set <namespace>/<key> <value>")
	fmt.Fprintln(os.Stderr, "  cwctl config get <namespace>/<key>")
	fmt.Fprintln(os.Stderr, "  cwctl config list <namespace>/")
	fmt.Fprintln(os.Stderr, "  cwctl config history <namespace>/<key>")
	fmt.Fprintln(os.Stderr, "  cwctl agent list")
	fmt.Fprintln(os.Stderr, "  cwctl health check")
}
