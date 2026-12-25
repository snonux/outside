//go:build mage

// Mage targets for the terminal client. `mage -l` lists them.
// Stdlib only on purpose: the mage build tag keeps these targets out
// of the module's dependencies.
package main

import (
	"os"
	"os/exec"
	"runtime"
)

// cli is the terminal client's package.
const cli = "./cmd/outside"

// Build compiles the terminal client into bin/ (bin/outside.exe on
// Windows). `just build` makes the server too, which needs the web page
// compiled first; the client does not.
func Build() error {
	out := "bin/outside"
	if runtime.GOOS == "windows" {
		out += ".exe"
	}
	return run("go", "build", "-trimpath", "-o", out, cli)
}

// Install puts the terminal client into GOBIN (~/go/bin by default),
// so that `outside` is on the PATH.
func Install() error {
	return run("go", "install", "-trimpath", cli)
}

// run starts a command with this repository as its working directory,
// its output going straight to the terminal.
func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}
