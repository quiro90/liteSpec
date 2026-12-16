package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/quiro90/liteSpec/internal/release"
	"github.com/quiro90/liteSpec/internal/ui"
)

// versionTimeout is the longest the notice may delay the installer.
const versionTimeout = 2 * time.Second

// checkVersion looks for a newer version in the background. The returned
// function waits for the answer and gives "" when there is none: being
// offline or a GitHub failure never gets in the way of installing.
func (a App) checkVersion() func() string {
	if a.Latest == nil {
		return func() string { return "" }
	}
	answer := make(chan string, 1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), versionTimeout)
		defer cancel()
		latest, err := a.Latest(ctx)
		if err != nil || !release.Newer(latest, a.Version) {
			latest = ""
		}
		answer <- latest
	}()
	return func() string { return <-answer }
}

// announce tells where to download a newer version, if there is one.
func (a App) announce(t *ui.Terminal, latest string) {
	if latest == "" {
		return
	}
	fmt.Fprintln(t)
	t.Status(ui.Update, fmt.Sprintf(t.Text(
		"Hay una nueva versión de LiteSpec: %s (tenés la %s). Descargala de:",
		"A new version of LiteSpec is available: %s (you have %s). Download it from:",
	), latest, a.Version))
	fmt.Fprintln(t, "  "+release.URL(latest))
}
