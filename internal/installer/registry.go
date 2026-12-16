package installer

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// registryFile lives in the user's home and records every installation, so
// project installations can be found again for an update or an uninstall.
const registryFile = dataFolder + "/installs.json"

type registry struct {
	Installs []registryEntry `json:"installs"`
}

type registryEntry struct {
	Scope   Scope    `json:"scope"`
	Path    string   `json:"path"`
	Agents  []string `json:"agents"`
	Version string   `json:"version"`
	Updated string   `json:"updated"`
}

// Record stores in the user's home the agents now installed at a location.
func Record(home string, scope Scope, location string, agents []string, version string) error {
	reg := readRegistry(home)
	reg.forget(scope, location)
	reg.Installs = append(reg.Installs, registryEntry{
		Scope: scope, Path: location, Agents: agents, Version: version,
		Updated: time.Now().Format(time.RFC3339),
	})
	return writeRegistry(home, reg)
}

// RegistryPath is the file where installations are recorded.
func RegistryPath(home string) string {
	return filepath.Join(home, filepath.FromSlash(registryFile))
}

// readRegistry returns an empty registry when the home is unknown or the file
// is missing or unreadable: it only helps to find installations and is never
// required.
func readRegistry(home string) registry {
	var reg registry
	if home == "" {
		return reg
	}
	if data, err := os.ReadFile(RegistryPath(home)); err == nil {
		_ = json.Unmarshal(data, &reg)
	}
	return reg
}

// writeRegistry replaces the file, or removes it when nothing is installed.
func writeRegistry(home string, reg registry) error {
	if home == "" {
		return nil
	}
	name := RegistryPath(home)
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

func (entry registryEntry) at(scope Scope, location string) bool {
	return entry.Scope == scope && samePath(entry.Path, location)
}

func (reg registry) find(scope Scope, location string) *registryEntry {
	for i := range reg.Installs {
		if reg.Installs[i].at(scope, location) {
			return &reg.Installs[i]
		}
	}
	return nil
}

func (reg *registry) forget(scope Scope, location string) {
	reg.Installs = slices.DeleteFunc(reg.Installs, func(entry registryEntry) bool { return entry.at(scope, location) })
}

func (reg registry) projects() []string {
	var paths []string
	for _, entry := range reg.Installs {
		if entry.Scope == ScopeProject {
			paths = append(paths, entry.Path)
		}
	}
	return paths
}

func samePath(a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if filepath.Separator == '\\' {
		return strings.EqualFold(a, b)
	}
	return a == b
}
