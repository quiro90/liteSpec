package main

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
)

const sourceTree = "lite.spec.steps"
const installLock = ".litespec-install.lock"

func installedSkillDestinations(root *os.Root, clients []agent) []string {
	files, _ := fs.Glob(packageFiles, sourceTree+"/*/*.md")
	var installed []string
	checked := make(map[string]bool)
	for _, a := range clients {
		for _, destination := range []string{a.skills, a.legacySkills} {
			if destination == "" || checked[destination] {
				continue
			}
			checked[destination] = true
			if info, _ := checkPath(root, destination, true, false, spanish); info == nil {
				continue
			}
			for _, name := range files {
				target := path.Join(destination, strings.TrimPrefix(name, sourceTree+"/"))
				if info, _ := checkPath(root, target, false, false, spanish); info != nil {
					installed = append(installed, destination+"/")
					break
				}
			}
		}
	}
	return installed
}

// install writes the skills of the selected clients and removes profiles left
// by older versions. Clients in previous that are no longer selected lose their
// skills when no selected client shares the folder.
func install(root *os.Root, menu terminal, s scope, clients, selected []agent, previous []string, executable string) (err error) {
	var skills []fileChange
	var folders, destinations []string
	for _, agent := range selected {
		if !slices.Contains(destinations, agent.skills) {
			destinations = append(destinations, agent.skills)
		}
	}
	for _, destination := range destinations {
		changes, skillFolders, err := skillChanges(destination)
		if err != nil {
			return err
		}
		skills = append(skills, changes...)
		folders = append(folders, skillFolders...)
	}

	var dropped []agent
	for _, a := range clients {
		if slices.Contains(previous, a.name) && !slices.ContainsFunc(selected, func(chosen agent) bool { return chosen.name == a.name }) {
			dropped = append(dropped, a)
		}
	}

	if err := root.Mkdir(installLock, 0o755); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf(menu.text(
				"existe %s en el proyecto. Si se interrumpió una instalación, quitá esa carpeta vacía cuando ya no haya otro instalador en ejecución",
				"%s already exists in the project. If an installation was interrupted, remove that empty folder once no other installer is running",
			), installLock)
		}
		return err
	}
	defer func() { err = errors.Join(err, root.Remove(installLock)) }()

	// Check every destination before replacing any installed file.
	if s == scopeProject {
		if _, err := checkPath(root, ".litespec", true, false, menu.language); err != nil {
			return err
		}
	}
	for _, change := range skills {
		if _, err := checkPath(root, change.name, false, change.remove, menu.language); err != nil {
			return err
		}
	}
	if s == scopeProject {
		if err := root.MkdirAll(".litespec", 0o755); err != nil {
			return err
		}
	}
	// Every installation starts from empty LiteSpec folders, without profiles.
	for _, destination := range destinations {
		if _, err := clearSkills(root, destination, menu.language); err != nil {
			return err
		}
	}
	for _, a := range selected {
		if _, err := clearProfiles(root, a, menu.language); err != nil {
			return err
		}
	}
	for _, a := range dropped {
		removed, err := clearProfiles(root, a, menu.language)
		if err != nil {
			return err
		}
		if !slices.Contains(destinations, a.skills) {
			if _, err := clearSkills(root, a.skills, menu.language); err != nil {
				return err
			}
		}
		if _, err := clearLegacySkills(root, a, menu.language); err != nil {
			return err
		}
		menu.status("−", "#FA8072", fmt.Sprintf(menu.text("%s desinstalado (perfiles eliminados: %d).", "%s uninstalled (profiles removed: %d)."), a.name, removed))
	}
	for _, change := range skills {
		if _, err := applyChange(root, change, menu.language); err != nil {
			return err
		}
	}
	for _, a := range selected {
		if _, err := clearLegacySkills(root, a, menu.language); err != nil {
			return err
		}
		fmt.Fprintf(menu.out, menu.text("Agente: %s\n", "Agent: %s\n"), a.name)
		menu.status("✓", "#64C49D", fmt.Sprintf(menu.text("Skills copiadas y verificadas en %s.", "Skills copied and verified in %s."), filepath.Join(root.Name(), a.skills)))
		if a.name == "Zed" {
			fmt.Fprintln(menu.out, menu.text("Zed usa el flujo normal y conserva la configuración de Codex.", "Zed uses the standard workflow and preserves the Codex configuration."))
		}
	}
	if s == scopeUser {
		fmt.Fprintln(menu.out, menu.text("Abrí una nueva sesión del agente para cargar las skills.", "Start a new agent session to load the skills."))
		return nil
	}
	ignoreEntries, err := askGitignore(root, menu, destinations, folders, executable)
	if err != nil && !errors.Is(err, installationCancelled(menu.language)) {
		return fmt.Errorf(menu.text(
			"instalación completada, pero no se pudo preparar la actualización de .gitignore: %w",
			"installation completed, but the .gitignore update could not be prepared: %w",
		), err)
	}
	if len(ignoreEntries) > 0 {
		count, err := updateGitignore(root, ignoreEntries, menu.language)
		if err != nil {
			return fmt.Errorf(menu.text(
				"skills instaladas, pero falló la actualización de .gitignore: %w",
				"skills installed, but .gitignore could not be updated: %w",
			), err)
		}
		fmt.Fprintf(menu.out, menu.text(".gitignore: %d reglas añadidas.\n", ".gitignore: %d rules added.\n"), count)
	}
	fmt.Fprintln(menu.out, menu.text("Abrí una nueva sesión del agente para cargar las skills.", "Start a new agent session to load the skills."))
	return nil
}

func skillChanges(destination string) ([]fileChange, []string, error) {
	var changes []fileChange
	var folders []string
	err := fs.WalkDir(packageFiles, sourceTree, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if name == sourceTree {
			return nil
		}
		target := path.Join(destination, strings.TrimPrefix(name, sourceTree+"/"))
		if entry.IsDir() {
			folders = append(folders, target+"/")
			return nil
		}
		data, err := packageFiles.ReadFile(name)
		if err == nil {
			changes = append(changes, fileChange{name: target, content: data})
		}
		return err
	})
	return changes, folders, err
}

// Walk each component so existing links (including Windows junctions) are
// rejected even if their targets are inside the project.
func checkPath(root *os.Root, name string, directory, removing bool, lang language) (fs.FileInfo, error) {
	current := ""
	for part := range strings.SplitSeq(name, "/") {
		current = path.Join(current, part)
		info, err := root.Lstat(current)
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		if info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
			return nil, fmt.Errorf(lang.text("no se admiten enlaces o junctions: %s", "links and junctions are unsupported: %s"), current)
		}
		if current != name || directory {
			if !info.IsDir() {
				if removing && current != name {
					return nil, nil
				}
				return nil, fmt.Errorf(lang.text("se esperaba una carpeta en %s", "expected a directory at %s"), current)
			}
		} else if !info.Mode().IsRegular() {
			return nil, fmt.Errorf(lang.text("se esperaba un archivo en %s", "expected a file at %s"), current)
		}
		if current == name {
			return info, nil
		}
	}
	return nil, fmt.Errorf(lang.text("ruta inválida: %q", "invalid path: %q"), name)
}

func applyChange(root *os.Root, change fileChange, lang language) (bool, error) {
	info, err := checkPath(root, change.name, false, change.remove, lang)
	if err != nil {
		return false, err
	}
	existed := info != nil
	if change.remove {
		if existed {
			return true, root.Remove(change.name)
		}
		return false, nil
	}
	if err := root.MkdirAll(path.Dir(change.name), 0o755); err != nil {
		return false, err
	}
	return existed, replaceFile(root, change.name, change.content, nil, lang)
}

// Prepare the complete replacement alongside its destination before renaming.
func replaceFile(root *os.Root, name string, data []byte, preserve fs.FileInfo, lang language) error {
	directory, err := root.OpenRoot(path.Dir(name))
	if err != nil {
		return err
	}
	defer directory.Close()
	name = path.Base(name)
	temporary := ".litespec-" + rand.Text() + ".tmp"
	file, err := directory.OpenFile(temporary, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
	if err != nil {
		return err
	}
	defer directory.Remove(temporary)
	_, writeErr := file.Write(data)
	if preserve != nil && writeErr == nil {
		writeErr = file.Chmod(preserve.Mode().Perm())
	}
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	if err := renameInDirectory(directory, temporary, name); err != nil {
		return err
	}
	actual, err := directory.ReadFile(name)
	if err != nil {
		return err
	}
	if !bytes.Equal(actual, data) {
		return fmt.Errorf(lang.text("falló la verificación de %s", "verification failed for %s"), name)
	}
	return nil
}

func renameInDirectory(directory *os.Root, from, to string) error {
	err := directory.Rename(from, to)
	const invalidWindowsHandle = syscall.Errno(6)
	if runtime.GOOS != "windows" || !errors.Is(err, invalidWindowsHandle) {
		return err
	}
	// Some Windows sandboxes reject the handle-relative rename. Keep the
	// directory open (without delete sharing) and verify the named directory
	// before retrying the same-directory replacement through Win32.
	held, heldErr := directory.Stat(".")
	named, namedErr := os.Stat(directory.Name())
	if heldErr != nil || namedErr != nil || !os.SameFile(held, named) {
		return err
	}
	return os.Rename(filepath.Join(directory.Name(), from), filepath.Join(directory.Name(), to))
}
