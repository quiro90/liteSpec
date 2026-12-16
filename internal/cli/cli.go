// Package cli runs the litespec command: it reads the arguments, asks what is
// missing and calls the installer.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/quiro90/liteSpec/internal/installer"
	"github.com/quiro90/liteSpec/internal/ui"
)

// App is the command with everything it takes from the outside.
type App struct {
	Version    string
	Executable string // path of the running binary, "" when unknown
	In         io.Reader
	Out        io.Writer
	Home       func() (string, error)
	// Latest looks for the latest published version; nil disables the notice.
	Latest func(context.Context) (string, error)
}

// Run executes the command with the arguments that follow its name.
func (a App) Run(args []string) error {
	if len(args) == 1 {
		switch args[0] {
		case "--version", "-version", "version":
			fmt.Fprintln(a.Out, a.Version)
			return nil
		case "--help", "-h", "help":
			return a.help()
		}
	}
	o, err := parseOptions(args)
	if errors.Is(err, flag.ErrHelp) {
		return a.help()
	}
	if err != nil {
		return err
	}
	return a.init(o)
}

func (a App) help() error {
	_, err := fmt.Fprintln(a.Out, "Uso / Usage:", usage)
	return err
}

// action is what the person wants to do.
type action int

const (
	installProject action = iota
	installUser
	uninstallAll
)

func (a App) init(o options) error {
	newVersion := a.checkVersion() // runs while the language is chosen
	t := ui.New(a.In, a.Out, o.lang, o.plain)
	defer t.Close()
	if err := a.welcome(t, o.lang); err != nil {
		return err
	}

	project, err := openProject(o.project)
	if err != nil {
		return err
	}
	defer project.Close()
	home, homeErr := a.resolveHome()

	if t.Interactive {
		fmt.Fprintf(t, t.Text("Proyecto: %s\n", "Project: %s\n"), project.Name())
	} else {
		fmt.Fprintf(t, t.Text("LiteSpec %s - proyecto: %s\n", "LiteSpec %s - project: %s\n"), a.Version, project.Name())
	}
	found := installer.TakeSurvey(home, project)
	found.Report(t)
	fmt.Fprintln(t, t.Text(
		"Aviso: LiteSpec es experimental. Revisa las specs, los cambios y las verificaciones del agente antes de confiar en ellos.",
		"LiteSpec is experimental. Review agent-produced specs, changes, and checks before relying on them.",
	))
	a.announce(t, newVersion())
	if t.Interactive {
		fmt.Fprintln(t)
	}

	todo, err := chooseAction(t, o, found.Any())
	if err != nil {
		return err
	}
	switch todo {
	case uninstallAll:
		if !found.Any() {
			fmt.Fprintln(t, t.Text("No hay nada para desinstalar.", "Nothing to uninstall."))
			return nil
		}
		return found.Uninstall(t)
	case installUser:
		if home == "" {
			return fmt.Errorf(t.Text("no se encontró la carpeta del usuario: %w", "the user folder was not found: %w"), homeErr)
		}
		root, err := os.OpenRoot(home)
		if err != nil {
			return err
		}
		defer root.Close()
		fmt.Fprintf(t, t.Text("Instalación global en %s\n", "Global installation in %s\n"), home)
		if missing := installer.WithoutGlobalFolder(); len(missing) > 0 {
			fmt.Fprintf(t, t.Text("Sin carpeta global conocida (instalalos por proyecto): %s.\n", "No known global folder (install them per project): %s.\n"), strings.Join(missing, ", "))
		}
		return a.install(t, root, home, found.Global, found.Current)
	default:
		return a.install(t, project, home, found.Current, found.Global)
	}
}

// welcome shows the title and asks for the language on interactive terminals.
func (a App) welcome(t *ui.Terminal, lang ui.Language) error {
	if !t.Interactive {
		return nil
	}
	t.Open("LITESPEC  " + a.Version)
	if lang == "" {
		choice, err := t.Choose(ui.Question{Title: "Idioma / Language", Options: []string{"Español", "English"}})
		if err != nil {
			return err
		}
		t.Language = []ui.Language{ui.Spanish, ui.English}[choice]
	}
	t.Slogan(t.Text("Especificaciones breves, gran flexibilidad.", "Short specs, plenty of flexibility."))
	return nil
}

func openProject(path string) (*os.Root, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return nil, err
	}
	return os.OpenRoot(path)
}

// resolveHome returns the user's home with links resolved, or "" when unknown.
func (a App) resolveHome() (string, error) {
	home, err := a.Home()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(home); err == nil {
		home = resolved
	}
	return home, nil
}

// chooseAction follows the options or asks for the scope and, when something
// is installed, offers uninstalling it all.
func chooseAction(t *ui.Terminal, o options, installed bool) (action, error) {
	switch {
	case o.uninstall:
		return uninstallAll, nil
	case o.global:
		return installUser, nil
	case o.projectSet:
		return installProject, nil
	}
	q := ui.Question{
		Title:  t.Text("¿Dónde instalar?", "Where to install?"),
		Prompt: t.Text("Alcance [1]", "Scope [1]"),
		Options: []string{
			t.Text("Solo este proyecto", "This project only"),
			t.Text("Para todos mis proyectos (usuario)", "For all my projects (user)"),
		},
	}
	if installed {
		q.Options = append(q.Options, t.Text("Desinstalar de todos los lugares detectados", "Uninstall from every detected location"))
	}
	choice, err := t.Choose(q)
	return action(choice), err
}

// install asks for the agents, installs them under root and records it.
func (a App) install(t *ui.Terminal, root *os.Root, home string, current, other installer.Location) error {
	if current.Installed() {
		fmt.Fprintln(t, t.Text(
			"Los agentes ya instalados vienen marcados. Se reinstalan desde cero; si desmarcás uno, se desinstala. Se conservan las demás skills y los datos en .litespec/.",
			"Installed agents come pre-selected. They are reinstalled from scratch; unmarking one uninstalls it. Other skills and data in .litespec/ are preserved.",
		))
		if t.Interactive {
			fmt.Fprintln(t)
		}
	}
	selected, err := chooseAgents(t, current, other)
	if err != nil {
		return err
	}
	err = installer.Install(root, t, installer.Request{
		Scope: current.Scope, Selected: selected, Previous: current.Agents, Executable: a.Executable,
	})
	if err != nil || home == "" {
		return err
	}
	if err := installer.Record(home, current.Scope, root.Name(), installer.Names(selected), a.Version); err != nil {
		fmt.Fprintf(t, t.Text("Aviso: no se pudo actualizar el registro %s: %v\n", "Warning: the registry %s could not be updated: %v\n"), installer.RegistryPath(home), err)
	}
	return nil
}

// chooseAgents marks the clients installed in the chosen scope; installations
// in the other scope are shown but not marked.
func chooseAgents(t *ui.Terminal, current, other installer.Location) ([]installer.Agent, error) {
	otherLabel := t.Text("[en el proyecto]", "[in project]")
	if other.Scope == installer.ScopeUser {
		otherLabel = "[global]"
	}
	clients := installer.Catalog(current.Scope)
	q := ui.Question{
		Title:   t.Text("Elegí los agentes que querés instalar", "Choose the agents to install"),
		Prompt:  t.Text("Agentes (ej. 1,2,4)", "Agents (e.g. 1,2,4)"),
		Options: installer.Names(clients),
	}
	var marked []int
	for index, name := range q.Options {
		if slices.Contains(current.Agents, name) {
			q.Options[index] += " " + t.Text("✓ instalado", "✓ installed")
			marked = append(marked, index)
		}
		if slices.Contains(other.Agents, name) {
			q.Options[index] += " " + otherLabel
		}
	}
	choices, err := t.ChooseMany(q, marked)
	if err != nil {
		return nil, err
	}
	selected := make([]installer.Agent, len(choices))
	for i, choice := range choices {
		selected[i] = clients[choice]
	}
	return selected, nil
}
