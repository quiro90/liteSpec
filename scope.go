package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// scope is where the skills are installed: one project or every project of the user.
type scope string

const (
	scopeProject scope = "project"
	scopeUser    scope = "user"
)

// userHome is replaceable so tests never touch the real home folder.
var userHome = os.UserHomeDir

// registryFile lives in the user's home and records every installation, so
// project installations can be found again for an update or an uninstall.
const registryFile = ".litespec/installs.json"

type registry struct {
	Installs []registryEntry `json:"installs"`
}

type registryEntry struct {
	Scope   scope    `json:"scope"`
	Path    string   `json:"path"`
	Agents  []string `json:"agents"`
	Version string   `json:"version"`
	Updated string   `json:"updated"`
}

func registryPath(home string) string {
	return filepath.Join(home, filepath.FromSlash(registryFile))
}

// readRegistry returns an empty registry when the file is missing or unreadable:
// it only helps to find installations and is never required.
func readRegistry(home string) registry {
	var reg registry
	data, err := os.ReadFile(registryPath(home))
	if err == nil {
		_ = json.Unmarshal(data, &reg)
	}
	return reg
}

func (reg registry) find(s scope, location string) *registryEntry {
	for i := range reg.Installs {
		if reg.Installs[i].Scope == s && samePath(reg.Installs[i].Path, location) {
			return &reg.Installs[i]
		}
	}
	return nil
}

func (reg registry) projects() []registryEntry {
	var projects []registryEntry
	for _, entry := range reg.Installs {
		if entry.Scope == scopeProject {
			projects = append(projects, entry)
		}
	}
	return projects
}

func samePath(a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if filepath.Separator == '\\' {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// record stores the agents now installed at a location; no agents removes it.
func (reg *registry) record(s scope, location string, names []string) {
	reg.Installs = slices.DeleteFunc(reg.Installs, func(entry registryEntry) bool {
		return entry.Scope == s && samePath(entry.Path, location)
	})
	if len(names) > 0 {
		reg.Installs = append(reg.Installs, registryEntry{
			Scope: s, Path: location, Agents: names, Version: version,
			Updated: time.Now().Format(time.RFC3339),
		})
	}
}

func writeRegistry(home string, reg registry) error {
	name := registryPath(home)
	if len(reg.Installs) == 0 {
		if err := os.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(reg, "", "  ")
	if err != nil {
		return err
	}
	temporary := name + "." + rand.Text() + ".tmp"
	if err := os.WriteFile(temporary, append(data, '\n'), 0o644); err != nil {
		return err
	}
	if err := os.Rename(temporary, name); err != nil {
		os.Remove(temporary)
		return err
	}
	return nil
}

// packageFolders are the skill folders LiteSpec owns inside a skills destination.
func packageFolders() []string {
	entries, _ := fs.ReadDir(packageFiles, sourceTree)
	var folders []string
	for _, entry := range entries {
		if entry.IsDir() {
			folders = append(folders, entry.Name())
		}
	}
	return folders
}

// clearSkills removes the LiteSpec folders of a destination, keeping other skills.
func clearSkills(root *os.Root, destination string, lang language) (bool, error) {
	removed := false
	for _, folder := range packageFolders() {
		name := path.Join(destination, folder)
		info, err := checkPath(root, name, true, true, lang)
		if err != nil {
			return removed, err
		}
		if info == nil {
			continue
		}
		if err := root.RemoveAll(name); err != nil {
			return removed, err
		}
		removed = true
	}
	return removed, nil
}

// profileFiles lists the LiteSpec subagent profiles of a client: every file
// named litespec-* in its profiles folder.
func profileFiles(root *os.Root, a agent) []string {
	if a.profiles == "" {
		return nil
	}
	if info, _ := checkPath(root, a.profiles, true, false, spanish); info == nil {
		return nil
	}
	entries, err := fs.ReadDir(root.FS(), a.profiles)
	if err != nil {
		return nil
	}
	var names []string
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "litespec-") && entry.Type().IsRegular() {
			names = append(names, path.Join(a.profiles, entry.Name()))
		}
	}
	return names
}

// clearProfiles removes the LiteSpec subagent profiles of a client.
func clearProfiles(root *os.Root, a agent, lang language) (int, error) {
	count := 0
	for _, name := range profileFiles(root, a) {
		if _, err := applyChange(root, fileChange{name: name, remove: true}, lang); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

// location is one place where LiteSpec may be installed.
type location struct {
	scope   scope
	path    string
	clients []agent
	agents  []string // clients installed there
	folders []string // skills destinations with LiteSpec
}

// clearLegacySkills only visits a real directory. DAEX can leave .ade as a
// compatibility link to .daex, which is already handled at its current path.
func clearLegacySkills(root *os.Root, a agent, lang language) (bool, error) {
	if a.legacySkills == "" {
		return false, nil
	}
	if info, _ := checkPath(root, a.legacySkills, true, false, lang); info == nil {
		return false, nil
	}
	return clearSkills(root, a.legacySkills, lang)
}

// detect reports the clients installed under root. The registry names them;
// a folder without a registry entry is credited to its first client.
func detect(root *os.Root, s scope, clients []agent, reg registry) location {
	found := location{scope: s, path: root.Name(), clients: clients, folders: installedSkillDestinations(root, clients)}
	entry := reg.find(s, root.Name())
	credited := make(map[string]bool)
	for _, a := range clients {
		if !slices.Contains(found.folders, a.skills+"/") && !slices.Contains(found.folders, a.legacySkills+"/") {
			continue
		}
		registered := entry != nil && (slices.Contains(entry.Agents, a.name) ||
			a.legacyName != "" && slices.Contains(entry.Agents, a.legacyName))
		if registered || entry == nil && !credited[a.skills] {
			found.agents = append(found.agents, a.name)
		}
		credited[a.skills] = true
	}
	return found
}

// survey is what the installer found before asking anything.
type survey struct {
	home     string
	global   location
	current  location
	projects []registryEntry // registered project installations, current one included
	reg      registry
}

func (found survey) any() bool {
	return len(found.global.agents) > 0 || len(found.current.agents) > 0 || len(found.projects) > 0
}

func takeSurvey(home string, project *os.Root) survey {
	found := survey{home: home, reg: readRegistry(home)}
	if home != "" {
		if root, err := os.OpenRoot(home); err == nil {
			found.global = detect(root, scopeUser, catalog(scopeUser), found.reg)
			root.Close()
		}
	}
	found.current = detect(project, scopeProject, catalog(scopeProject), found.reg)
	found.projects = found.reg.projects()
	if len(found.current.agents) > 0 && found.reg.find(scopeProject, project.Name()) == nil {
		found.projects = append(found.projects, registryEntry{Scope: scopeProject, Path: project.Name(), Agents: found.current.agents})
	}
	return found
}

// report prints the installations found in both scopes.
func (found survey) report(menu terminal) {
	if !found.any() {
		menu.status("○", "#FA8072", menu.text("No se detectaron instalaciones de LiteSpec.", "No LiteSpec installations detected."))
		return
	}
	if len(found.global.agents) > 0 {
		menu.status("✓", "#64C49D", fmt.Sprintf(menu.text(
			"Instalación global (todos tus proyectos): %s.", "Global installation (all your projects): %s."),
			strings.Join(found.global.agents, ", ")))
	} else {
		fmt.Fprintln(menu.out, menu.text("Sin instalación global.", "No global installation."))
	}
	if len(found.current.agents) > 0 {
		menu.status("✓", "#64C49D", fmt.Sprintf(menu.text(
			"Este proyecto: %s (%s).", "This project: %s (%s)."),
			strings.Join(found.current.agents, ", "), strings.Join(found.current.folders, ", ")))
	} else {
		fmt.Fprintln(menu.out, menu.text("Este proyecto: sin instalación.", "This project: not installed."))
	}
	if count := len(found.projects); count > 0 {
		fmt.Fprintf(menu.out, menu.text("Proyectos con LiteSpec registrados: %d.\n", "Registered projects with LiteSpec: %d.\n"), count)
	}
	if len(found.global.agents) > 0 && len(found.current.agents) > 0 {
		fmt.Fprintln(menu.out, menu.text(
			"Hay una instalación global y otra en este proyecto: el agente puede ver las dos.",
			"There is a global installation and one in this project: the agent may see both.",
		))
	}
}

// uninstall removes LiteSpec from every installation found, keeping .litespec/ data.
func uninstall(menu terminal, found survey) error {
	type target struct {
		scope scope
		path  string
	}
	var targets []target
	if len(found.global.agents) > 0 {
		targets = append(targets, target{scopeUser, found.home})
	}
	for _, entry := range found.projects {
		targets = append(targets, target{scopeProject, entry.Path})
	}
	fmt.Fprintln(menu.out)
	fmt.Fprintln(menu.out, menu.text("Se quitará LiteSpec de:", "LiteSpec will be removed from:"))
	for _, t := range targets {
		label := t.path
		if t.scope == scopeUser {
			label = menu.text("global ", "global ") + t.path
		}
		fmt.Fprintln(menu.out, "  • "+label)
	}
	fmt.Fprintln(menu.out, menu.text(
		"Se conservan los datos de .litespec/ de cada proyecto y las demás skills.",
		"Each project's .litespec/ data and other skills are kept.",
	))
	choice, err := menu.choose(menu.text("¿Desinstalar?", "Uninstall?"), "", menu.text("Desinstalar [1]", "Uninstall [1]"),
		[]string{menu.text("No, cancelar", "No, cancel"), menu.text("Sí, desinstalar todo", "Yes, uninstall everything")}, 0,
		menu.text("opción inválida", "invalid option"))
	if err != nil {
		return err
	}
	if choice != 1 {
		return installationCancelled(menu.language)
	}

	reg := found.reg
	var failures []error
	for _, t := range targets {
		removed, err := removeInstallation(t.scope, t.path, menu)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			menu.status("!", "#FA8072", fmt.Sprintf(menu.text("No se encontró %s; se quita del registro.", "%s was not found; removed from the registry."), t.path))
		case err != nil:
			failures = append(failures, fmt.Errorf("%s: %w", t.path, err))
			continue
		default:
			menu.status("✓", "#64C49D", fmt.Sprintf(menu.text("Quitado de %s (%d elementos).", "Removed from %s (%d items)."), t.path, removed))
		}
		reg.record(t.scope, t.path, nil)
	}
	if err := writeRegistry(found.home, reg); err != nil {
		failures = append(failures, err)
	}
	return errors.Join(failures...)
}

func removeInstallation(s scope, location string, menu terminal) (int, error) {
	if _, err := os.Stat(location); err != nil {
		return 0, err
	}
	root, err := os.OpenRoot(location)
	if err != nil {
		return 0, err
	}
	defer root.Close()
	count := 0
	cleared := make(map[string]bool)
	for _, a := range catalog(s) {
		if !cleared[a.skills] {
			cleared[a.skills] = true
			removed, err := clearSkills(root, a.skills, menu.language)
			if err != nil {
				return count, err
			}
			if removed {
				count++
			}
		}
		removedLegacy, err := clearLegacySkills(root, a, menu.language)
		if err != nil {
			return count, err
		}
		if removedLegacy {
			count++
		}
		removed, err := clearProfiles(root, a, menu.language)
		if err != nil {
			return count, err
		}
		count += removed
	}
	return count, nil
}
