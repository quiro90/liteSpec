package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/quiro90/liteSpec/internal/ui"
)

const usage = "litespec [init [--project <path> | --global | --uninstall] [--lang es|en] [--plain]] | litespec --version"

// options are the arguments of litespec init.
type options struct {
	project    string
	projectSet bool
	global     bool
	uninstall  bool
	plain      bool
	lang       ui.Language // empty to ask
}

// parseOptions returns flag.ErrHelp when the help was requested.
func parseOptions(args []string) (options, error) {
	var o options
	if len(args) > 0 {
		if args[0] != "init" {
			return o, fmt.Errorf("comando desconocido / unknown command %q. %s", args[0], usage)
		}
		args = args[1:]
	}
	flags := flag.NewFlagSet("init", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&o.project, "project", ".", "")
	flags.BoolVar(&o.global, "global", false, "")
	flags.BoolVar(&o.uninstall, "uninstall", false, "")
	flags.BoolVar(&o.plain, "plain", false, "")
	flags.StringVar((*string)(&o.lang), "lang", "", "")
	if err := flags.Parse(args); err != nil {
		return o, err
	}
	flags.Visit(func(f *flag.Flag) { o.projectSet = o.projectSet || f.Name == "project" })
	if flags.NArg() != 0 || o.project == "" || o.global && (o.uninstall || o.projectSet) {
		return o, errors.New(usage)
	}
	if o.lang != "" && o.lang != ui.Spanish && o.lang != ui.English {
		return o, errors.New("idioma inválido / invalid language (es, en)")
	}
	return o, nil
}
