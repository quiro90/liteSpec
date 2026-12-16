package installer

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/quiro90/liteSpec/internal/ui"
)

// target is an installation to remove.
type target struct {
	scope Scope
	path  string
}

func (s Survey) targets() []target {
	var targets []target
	if s.Global.Installed() {
		targets = append(targets, target{ScopeUser, s.home})
	}
	for _, path := range s.projects {
		targets = append(targets, target{ScopeProject, path})
	}
	return targets
}

// Uninstall asks for confirmation and removes LiteSpec from every installation
// found, keeping the .litespec/ data.
func (s Survey) Uninstall(t *ui.Terminal) error {
	targets := s.targets()
	if err := confirmUninstall(t, targets); err != nil {
		return err
	}

	var failures []error
	for _, place := range targets {
		removed, err := removeInstallation(place, t.Language)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			t.Status(ui.Warning, fmt.Sprintf(t.Text("No se encontró %s; se quita del registro.", "%s was not found; removed from the registry."), place.path))
		case err != nil:
			failures = append(failures, fmt.Errorf("%s: %w", place.path, err))
			continue
		default:
			t.Status(ui.Done, fmt.Sprintf(t.Text("Quitado de %s (%d elementos).", "Removed from %s (%d items)."), place.path, removed))
		}
		s.reg.forget(place.scope, place.path)
	}
	if err := writeRegistry(s.home, s.reg); err != nil {
		failures = append(failures, err)
	}
	return errors.Join(failures...)
}

func confirmUninstall(t *ui.Terminal, targets []target) error {
	fmt.Fprintln(t)
	fmt.Fprintln(t, t.Text("Se quitará LiteSpec de:", "LiteSpec will be removed from:"))
	for _, place := range targets {
		label := place.path
		if place.scope == ScopeUser {
			label = "global " + label
		}
		fmt.Fprintln(t, "  • "+label)
	}
	fmt.Fprintln(t, t.Text(
		"Se conservan los datos de .litespec/ de cada proyecto y las demás skills.",
		"Each project's .litespec/ data and other skills are kept.",
	))
	if t.Interactive {
		fmt.Fprintln(t)
	}
	choice, err := t.Choose(ui.Question{
		Title:  t.Text("¿Desinstalar?", "Uninstall?"),
		Prompt: t.Text("Desinstalar [1]", "Uninstall [1]"),
		Options: []string{
			t.Text("No, cancelar", "No, cancel"),
			t.Text("Sí, desinstalar todo", "Yes, uninstall everything"),
		},
	})
	if err == nil && choice != 1 {
		return ui.Cancelled(t.Language)
	}
	return err
}

// removeInstallation returns how many folders and profiles it removed.
func removeInstallation(place target, lang ui.Language) (int, error) {
	if _, err := os.Stat(place.path); err != nil {
		return 0, err
	}
	root, err := os.OpenRoot(place.path)
	if err != nil {
		return 0, err
	}
	defer root.Close()

	count := 0
	for _, a := range Catalog(place.scope) {
		// Clients that share a folder find it already empty.
		skills, err := clearSkills(root, a.skills, lang)
		if err != nil {
			return count, err
		}
		legacy, err := clearLegacySkills(root, a, lang)
		if err != nil {
			return count, err
		}
		profiles, err := clearProfiles(root, a)
		if err != nil {
			return count, err
		}
		for _, removed := range []bool{skills, legacy} {
			if removed {
				count++
			}
		}
		count += profiles
	}
	return count, nil
}
