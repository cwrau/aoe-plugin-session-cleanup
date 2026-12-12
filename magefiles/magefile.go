//go:build mage

package main

import (
	"fmt"

	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

// Default is what `go run mage.go` (no target given) runs.
var Default = Check

// workerBinary matches aoe-plugin.toml's own [[runtime.build]] command
// exactly, so `mage build` and the plugin's real build step never drift.
const (
	workerBinary  = ".aoe-build/session-cleanup-worker"
	workerPackage = "./cmd/session-cleanup-worker"
)

// Build compiles the plugin worker binary.
func Build() error {
	return sh.RunV("go", "build", "-o", workerBinary, workerPackage)
}

// Test runs the full test suite.
func Test() error {
	return sh.RunV("go", "test", "./...")
}

// TestRace runs the full test suite with the race detector.
func TestRace() error {
	return sh.RunV("go", "test", "-race", "./...")
}

// Vet runs go vet.
func Vet() error {
	return sh.RunV("go", "vet", "./...")
}

// Fmt fails and lists any file that isn't gofmt-clean. It never rewrites —
// run `gofmt -w .` yourself if that's what you want.
func Fmt() error {
	out, err := sh.Output("gofmt", "-l", ".")
	if err != nil {
		return err
	}
	if out != "" {
		return fmt.Errorf("gofmt needs to be run on:\n%s", out)
	}
	return nil
}

// Lint runs golangci-lint, the tool pinned in magefiles/go.mod, against the main module.
func Lint() error {
	bin, err := sh.Output("go", "-C", "magefiles", "tool", "-n", "golangci-lint")
	if err != nil {
		return err
	}
	return sh.RunV(bin, "run", "./...")
}

// Check runs everything a change should be gated on, in the order a
// failure is cheapest to see: fmt, vet, lint, then the test suite.
func Check() {
	mg.SerialDeps(Fmt, Vet, Lint, Test)
}
