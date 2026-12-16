package installer

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/quiro90/liteSpec/internal/ui"
)

// Location is one place where LiteSpec may be installed.
type Location struct {
	Scope   Scope
	Agents  []string // clients installed there
	folders []string // skills destinations with LiteSpec
}

// Installed reports whether any client has LiteSpec there.
func (l Location) Installed() bool {
	return len(l.Agents) > 0
}

// Survey is what the installer found before asking anything.
type Survey struct {
	Global  Location
	Current Location

	home     string
	projects []string // registered project installations, current one included
	reg      registry
}

// Any reports whether LiteSpec was found anywhere.
func (s Survey) Any() bool {
	return s.Global.Installed() || s.Current.Installed() || len(s.projects) > 0
}

// TakeSurvey looks for installations in the home ("" when unknown), in the
// project and in the registry.
func TakeSurvey(home string, project *os.Root) Survey {
	reg := readRegistry(home)
	found := Survey{
		Global:   Location{Scope: ScopeUser},
		Current:  detect(project, ScopeProject, reg),
		home:     home,
		projects: reg.projects(),
		reg:      reg,
	}
	if home != "" {
		if root, err := os.OpenRoot(home); err == nil {
			found.Global = detect(root, ScopeUser, reg)
			root.Close()
		}
	}
	if found.Current.Installed() && reg.find(ScopeProject, project.Name()) == nil {
		found.projects = append(found.projects, project.Name())
	}
	return found
}

// detect reports the clients installed under root. The registry names them;
// a folder without a registry entry is credited to its first client.
func detect(root *os.Root, scope Scope, reg registry) Location {
	clients := Catalog(scope)
	found := Location{Scope: scope, folders: destinationsWithSkills(root, clients)}
	entry := reg.find(scope, root.Name())
	credited := make(map[string]bool)
	for _, a := range clients {
		if !slices.Contains(found.folders, a.skills) && !slices.Contains(found.folders, a.legacySkills) {
			continue
		}
		registered := entry != nil && (slices.Contains(entry.Agents, a.Name) ||
			a.legacyName != "" && slices.Contains(entry.Agents, a.legacyName))
		if registered || entry == nil && !credited[a.skills] {
			found.Agents = append(found.Agents, a.Name)
		}
		credited[a.skills] = true
	}
	return found
}

// Report prints the installations found in both scopes.
func (s Survey) Report(t *ui.Terminal) {
	if !s.Any() {
		t.Status(ui.Nothing, t.Text("No se detectaron instalaciones de LiteSpec.", "No LiteSpec installations detected."))
		return
	}
	if s.Global.Installed() {
		t.Status(ui.Done, fmt.Sprintf(t.Text(
			"Instalación global (todos tus proyectos): %s.", "Global installation (all your projects): %s."),
			strings.Join(s.Global.Agents, ", ")))
	} else {
		fmt.Fprintln(t, t.Text("Sin instalación global.", "No global installation."))
	}
	if s.Current.Installed() {
		t.Status(ui.Done, fmt.Sprintf(t.Text(
			"Este proyecto: %s (%s/).", "This project: %s (%s/)."),
			strings.Join(s.Current.Agents, ", "), strings.Join(s.Current.folders, "/, ")))
	} else {
		fmt.Fprintln(t, t.Text("Este proyecto: sin instalación.", "This project: not installed."))
	}
	if count := len(s.projects); count > 0 {
		fmt.Fprintf(t, t.Text("Proyectos con LiteSpec registrados: %d.\n", "Registered projects with LiteSpec: %d.\n"), count)
	}
	if s.Global.Installed() && s.Current.Installed() {
		fmt.Fprintln(t, t.Text(
			"Hay una instalación global y otra en este proyecto: el agente puede ver las dos.",
			"There is a global installation and one in this project: the agent may see both.",
		))
	}
}
