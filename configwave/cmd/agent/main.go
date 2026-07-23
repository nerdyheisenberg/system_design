// Package main is the entry point for the ConfigWave data plane agent.
//
// The agent runs on each server that needs to receive configuration updates.
// It connects to the ConfigWave control plane via a long-lived gRPC stream,
// receives config updates in real-time, and applies them locally.
//
// This is a placeholder that will be fully implemented in Phase 3.
package main

import (
	"fmt"
	"os"
)

// Version is set at build time via ldflags.
var Version = "dev"

func main() {
	fmt.Fprintf(os.Stderr, "ConfigWave Agent %s\n", Version)
	fmt.Fprintln(os.Stderr, "Agent implementation coming in Phase 3.")
	fmt.Fprintln(os.Stderr, "The agent will:")
	fmt.Fprintln(os.Stderr, "  - Connect to the control plane via gRPC streaming")
	fmt.Fprintln(os.Stderr, "  - Receive config updates in real-time")
	fmt.Fprintln(os.Stderr, "  - Apply configs locally (file, signal, API, template)")
	fmt.Fprintln(os.Stderr, "  - Report health and acknowledge config receipt")
}
