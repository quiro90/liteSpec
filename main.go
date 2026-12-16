// LiteSpec installs its skills for coding agents.
package main

import (
	"fmt"
	"os"

	"github.com/charmbracelet/x/term"
	"github.com/quiro90/liteSpec/internal/cli"
	"github.com/quiro90/liteSpec/internal/release"
)

// version is replaced with the release tag by scripts/package.ps1.
var version = "v0.1.11"

func main() {
	app := cli.App{Version: version, In: os.Stdin, Out: os.Stdout, Home: os.UserHomeDir}
	app.Executable, _ = os.Executable()
	// Redirected output has nobody to notify about a new version.
	if term.IsTerminal(os.Stdout.Fd()) {
		app.Latest = release.Latest
	}
	if err := app.Run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "LiteSpec:", err)
		os.Exit(1)
	}
}
