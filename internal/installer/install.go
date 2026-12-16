// Package installer copies the LiteSpec skills into projects or the user's
// home, finds existing installations and removes them.
package installer

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"

	"github.com/quiro90/liteSpec/internal/ui"
)

const (
	dataFolder  = ".litespec"
	installLock = ".litespec-install.lock"
)

// Request describes one installation under a root.
type Request struct {
	Scope      Scope
	Selected   []Agent
	Previous   []string // clients installed now; those not selected are uninstalled
	Executable string   // offered for .gitignore when it is in the project root
}

func (r Request) selected(a Agent) bool {
	return slices.ContainsFunc(r.Selected, func(chosen Agent) bool { return chosen.Name == a.Name })
}

// destinations are the skills folders to write, without repeating shared ones.
func (r Request) destinations() []string {
	var folders []string
	for _, a := range r.Selected {
		if !slices.Contains(folders, a.skills) {
			folders = append(folders, a.skills)
		}
	}
	return folders
}

// dropped are the installed clients that are no longer selected.
func (r Request) dropped() []Agent {
	var clients []Agent
	for _, a := range Catalog(r.Scope) {
		if slices.Contains(r.Previous, a.Name) && !r.selected(a) {
			clients = append(clients, a)
		}
	}
	return clients
}

// Install writes the skills of the selected clients from scratch and removes
// profiles left by older versions. Dropped clients lose their skills when no
// selected client shares the folder.
func Install(root *os.Root, t *ui.Terminal, r Request) (err error) {
	destinations := r.destinations()
	var files []skillFile
	for _, destination := range destinations {
		destinationFiles, err := skillFiles(destination)
		if err != nil {
			return err
		}
		files = append(files, destinationFiles...)
	}

	unlock, err := lock(root, t.Language)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, unlock()) }()

	// Check every destination before replacing any installed file.
	for _, file := range files {
		if _, err := checkPath(root, file.name, false, false, t.Language); err != nil {
			return err
		}
	}
	if r.Scope == ScopeProject {
		if _, err := checkPath(root, dataFolder, true, false, t.Language); err != nil {
			return err
		}
		if err := root.MkdirAll(dataFolder, 0o755); err != nil {
			return err
		}
	}

	for _, destination := range destinations {
		if _, err := clearSkills(root, destination, t.Language); err != nil {
			return err
		}
	}
	for _, a := range r.dropped() {
		if err := drop(root, t, a, slices.Contains(destinations, a.skills)); err != nil {
			return err
		}
	}
	for _, file := range files {
		if err := writeFile(root, file.name, file.content, t.Language); err != nil {
			return err
		}
	}
	for _, a := range r.Selected {
		if err := finish(root, t, a); err != nil {
			return err
		}
	}
	if r.Scope == ScopeProject {
		if err := offerGitignore(root, t, destinations, r.Executable); err != nil {
			return err
		}
	}
	fmt.Fprintln(t, t.Text("Abrí una nueva sesión del agente para cargar las skills.", "Start a new agent session to load the skills."))
	return nil
}

// lock keeps two installers from working on the same root.
func lock(root *os.Root, lang ui.Language) (unlock func() error, err error) {
	err = root.Mkdir(installLock, 0o755)
	if errors.Is(err, fs.ErrExist) {
		return nil, fmt.Errorf(lang.Text(
			"existe %s en %s. Si se interrumpió una instalación, quitá esa carpeta vacía cuando ya no haya otro instalador en ejecución",
			"%s already exists in %s. If an installation was interrupted, remove that empty folder once no other installer is running",
		), installLock, root.Name())
	}
	return func() error { return root.Remove(installLock) }, err
}

// drop uninstalls a client that was unmarked; its skills stay when shared.
func drop(root *os.Root, t *ui.Terminal, a Agent, shared bool) error {
	profiles, err := clearProfiles(root, a)
	if err != nil {
		return err
	}
	if !shared {
		if _, err := clearSkills(root, a.skills, t.Language); err != nil {
			return err
		}
	}
	if _, err := clearLegacySkills(root, a, t.Language); err != nil {
		return err
	}
	t.Status(ui.Removed, fmt.Sprintf(t.Text("%s desinstalado (perfiles eliminados: %d).", "%s uninstalled (profiles removed: %d)."), a.Name, profiles))
	return nil
}

// finish removes what older versions left for a client and reports it.
func finish(root *os.Root, t *ui.Terminal, a Agent) error {
	if _, err := clearProfiles(root, a); err != nil {
		return err
	}
	if _, err := clearLegacySkills(root, a, t.Language); err != nil {
		return err
	}
	fmt.Fprintf(t, t.Text("Agente: %s\n", "Agent: %s\n"), a.Name)
	t.Status(ui.Done, fmt.Sprintf(t.Text("Skills copiadas y verificadas en %s.", "Skills copied and verified in %s."), filepath.Join(root.Name(), a.skills)))
	if a.Name == "Zed" {
		fmt.Fprintln(t, t.Text("Zed usa el flujo normal y conserva la configuración de Codex.", "Zed uses the standard workflow and preserves the Codex configuration."))
	}
	return nil
}

// offerGitignore asks what to exclude and updates .gitignore. Leaving the
// question keeps the file: the skills are already installed.
func offerGitignore(root *os.Root, t *ui.Terminal, destinations []string, executable string) error {
	entries, err := askGitignore(root, t, destinations, executable)
	if errors.Is(err, ui.Cancelled(t.Language)) {
		return nil
	}
	if err != nil {
		return fmt.Errorf(t.Text(
			"instalación completada, pero no se pudo preparar la actualización de .gitignore: %w",
			"installation completed, but the .gitignore update could not be prepared: %w",
		), err)
	}
	if len(entries) == 0 {
		return nil
	}
	count, err := updateGitignore(root, entries, t.Language)
	if err != nil {
		return fmt.Errorf(t.Text(
			"skills instaladas, pero falló la actualización de .gitignore: %w",
			"skills installed, but .gitignore could not be updated: %w",
		), err)
	}
	fmt.Fprintf(t, t.Text(".gitignore: %d reglas añadidas.\n", ".gitignore: %d rules added.\n"), count)
	return nil
}

// ignoredFolders are the .gitignore entries of the installed skills.
func ignoredFolders(destinations []string) []string {
	var entries []string
	for _, destination := range destinations {
		for _, folder := range skillFolders() {
			entries = append(entries, path.Join(destination, folder)+"/")
		}
	}
	return entries
}
