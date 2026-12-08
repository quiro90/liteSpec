package main

import (
	"embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

//go:embed lite.spec.steps/litespec-*/SKILL.md lite.spec.steps/litespec-shared/*.md
var packageFiles embed.FS

var version = "v0.1.10"

const usage = "litespec [init [--project <path> | --global | --uninstall] [--lang es|en] [--plain]] | litespec --version"

func main() {
	executable, _ := os.Executable()
	if err := run(os.Args[1:], os.Stdin, os.Stdout, executable); err != nil {
		fmt.Fprintln(os.Stderr, "LiteSpec:", err)
		os.Exit(1)
	}
}

func run(args []string, input io.Reader, out io.Writer, executable string) error {
	if len(args) == 1 {
		switch args[0] {
		case "--version", "-version", "version":
			fmt.Fprintln(out, version)
			return nil
		case "--help", "-h", "help":
			fmt.Fprintln(out, "Uso / Usage:", usage)
			return nil
		}
	}
	if len(args) > 0 {
		if args[0] != "init" {
			return fmt.Errorf("comando desconocido / unknown command %q. %s", args[0], usage)
		}
		args = args[1:]
	}
	flags := flag.NewFlagSet("init", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	project := flags.String("project", ".", "")
	global := flags.Bool("global", false, "")
	remove := flags.Bool("uninstall", false, "")
	lang := flags.String("lang", "", "")
	plain := flags.Bool("plain", false, "")
	if err := flags.Parse(args); errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(out, "Uso / Usage:", usage)
		return nil
	} else if err != nil {
		return err
	}
	projectSet := false
	flags.Visit(func(f *flag.Flag) { projectSet = projectSet || f.Name == "project" })
	if flags.NArg() != 0 || *project == "" || (*global && *remove) || (*global && projectSet) {
		return errors.New(usage)
	}
	if *lang != "" && *lang != string(spanish) && *lang != string(english) {
		return errors.New("idioma inválido / invalid language (es, en)")
	}

	menu, restore := newTerminal(input, out, language(*lang), *plain)
	defer restore()
	var intro strings.Builder
	if menu.interactive {
		fmt.Fprint(out, "\x1b[2J\x1b[H")
		menu.opening = true
		if *lang == "" {
			choice, err := menu.choose("Idioma / Language", "", "", []string{"Español", "English"}, 0, "")
			if err != nil {
				return err
			}
			menu.language = []language{spanish, english}[choice]
			menu.opening = false
		}
	}
	display := menu
	if menu.opening {
		display.out = &intro
	}
	if menu.interactive {
		display.slogan()
	}
	// The first form after the language shows what was printed so far.
	nextForm := func() {
		menu.intro = intro.String()
	}
	formShown := func() {
		menu.opening = false
		display = menu
	}

	projectPath, err := filepath.Abs(*project)
	if err != nil {
		return err
	}
	projectPath, err = filepath.EvalSymlinks(projectPath)
	if err != nil {
		return err
	}
	projectRoot, err := os.OpenRoot(projectPath)
	if err != nil {
		return err
	}
	defer projectRoot.Close()
	home, homeErr := resolveHome()

	if menu.interactive {
		fmt.Fprintf(display.out, menu.text("Proyecto: %s\n", "Project: %s\n"), projectPath)
	} else {
		fmt.Fprintf(out, menu.text("LiteSpec %s - proyecto: %s\n", "LiteSpec %s - project: %s\n"), version, projectPath)
	}
	found := takeSurvey(home, projectRoot)
	found.report(display)
	fmt.Fprintln(display.out, menu.text(
		"Aviso: LiteSpec es experimental. Revisa las specs, los cambios y las verificaciones del agente antes de confiar en ellos.",
		"LiteSpec is experimental. Review agent-produced specs, changes, and checks before relying on them.",
	))
	if menu.interactive {
		fmt.Fprintln(display.out)
	}

	todo := installProject
	switch {
	case *remove:
		todo = uninstallAll
	case *global:
		todo = installUser
	case !projectSet:
		nextForm()
		if todo, err = chooseAction(menu, found.any()); err != nil {
			return err
		}
		formShown()
	}
	if todo == uninstallAll {
		if !found.any() {
			fmt.Fprintln(display.out, menu.text("No hay nada para desinstalar.", "Nothing to uninstall."))
			return nil
		}
		nextForm()
		return uninstall(menu, found)
	}

	s, root, current, other := scopeProject, projectRoot, found.current, found.global
	if todo == installUser {
		if home == "" {
			return fmt.Errorf(menu.text("no se encontró la carpeta del usuario: %w", "the user folder was not found: %w"), homeErr)
		}
		s, current, other = scopeUser, found.global, found.current
		if root, err = os.OpenRoot(home); err != nil {
			return err
		}
		defer root.Close()
		fmt.Fprintf(display.out, menu.text("Instalación global en %s\n", "Global installation in %s\n"), home)
		if missing := withoutGlobalFolder(); len(missing) > 0 {
			fmt.Fprintf(display.out, menu.text("Sin carpeta global conocida (instalalos por proyecto): %s.\n", "No known global folder (install them per project): %s.\n"), strings.Join(missing, ", "))
		}
	}
	if len(current.agents) > 0 {
		fmt.Fprintln(display.out, menu.text(
			"Los agentes ya instalados vienen marcados. Se reinstalan desde cero; si desmarcás uno, se desinstala. Se conservan las demás skills y los datos en .litespec/.",
			"Installed agents come pre-selected. They are reinstalled from scratch; unmarking one uninstalls it. Other skills and data in .litespec/ are preserved.",
		))
	}

	clients := catalog(s)
	options, marked := agentOptions(menu, clients, current, other)
	nextForm()
	choices, err := menu.chooseAgents(options, marked)
	if err != nil {
		return err
	}
	formShown()
	selected := make([]agent, len(choices))
	names := make([]string, len(choices))
	for i, choice := range choices {
		selected[i], names[i] = clients[choice], clients[choice].name
	}
	if err := install(root, menu, s, clients, selected, current.agents, executable); err != nil {
		return err
	}
	if home == "" {
		return nil
	}
	reg := readRegistry(home)
	reg.record(s, root.Name(), names)
	if err := writeRegistry(home, reg); err != nil {
		fmt.Fprintf(menu.out, menu.text("Aviso: no se pudo actualizar el registro %s: %v\n", "Warning: the registry %s could not be updated: %v\n"), registryPath(home), err)
	}
	return nil
}

// action is what the person chose to do in the scope menu.
type action int

const (
	installProject action = iota
	installUser
	uninstallAll
)

// chooseAction offers the scope and, when something is installed, uninstalling it all.
func chooseAction(menu terminal, installed bool) (action, error) {
	options := []string{
		menu.text("Solo este proyecto", "This project only"),
		menu.text("Para todos mis proyectos (usuario)", "For all my projects (user)"),
	}
	if installed {
		options = append(options, menu.text("Desinstalar de todos los lugares detectados", "Uninstall from every detected location"))
	}
	choice, err := menu.choose(menu.text("¿Dónde instalar?", "Where to install?"), "", menu.text("Alcance [1]", "Scope [1]"),
		options, 0, menu.text("alcance inválido", "invalid scope"))
	return action(choice), err
}

// resolveHome returns the user's home with links resolved, or "" when unknown.
func resolveHome() (string, error) {
	home, err := userHome()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(home); err == nil {
		home = resolved
	}
	return home, nil
}

// agentOptions labels each client and marks those installed in the chosen
// scope; installations in the other scope are shown but not marked.
func agentOptions(menu terminal, clients []agent, current, other location) ([]string, []int) {
	otherLabel := menu.text("[en el proyecto]", "[in project]")
	if other.scope == scopeUser {
		otherLabel = "[global]"
	}
	options := make([]string, len(clients))
	var marked []int
	for index, a := range clients {
		options[index] = a.name
		if slices.Contains(current.agents, a.name) {
			options[index] += " " + menu.text("✓ instalado", "✓ installed")
			marked = append(marked, index)
		}
		if slices.Contains(other.agents, a.name) {
			options[index] += " " + otherLabel
		}
	}
	return options, marked
}
