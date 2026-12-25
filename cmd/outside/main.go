// outside is the terminal client: the weather and the air on a screen
// with vi's keys, and a few commands for scripts. See package cli.
package main

import (
	"os"

	"git.buetow.org/outside/internal/cli"
)

func main() { os.Exit(cli.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }
