package installer

import (
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/quiro90/liteSpec/internal/ui"
	steps "github.com/quiro90/liteSpec/lite.spec.steps"
)

// skillFile is a packaged file with its path inside the installation root.
type skillFile struct {
	name    string
	content []byte
}

// skillFolders are the folders LiteSpec owns inside a skills destination.
func skillFolders() []string {
	entries, _ := fs.ReadDir(steps.Files, ".")
	folders := make([]string, len(entries))
	for i, entry := range entries {
		folders[i] = entry.Name()
	}
	return folders
}

// skillFiles lists every packaged file as it goes into a skills destination.
func skillFiles(destination string) ([]skillFile, error) {
	var files []skillFile
	err := fs.WalkDir(steps.Files, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := steps.Files.ReadFile(name)
		files = append(files, skillFile{path.Join(destination, name), data})
		return err
	})
	return files, err
}

// destinationsWithSkills lists the skills folders of the clients, current or
// legacy, that contain at least one LiteSpec file.
func destinationsWithSkills(root *os.Root, clients []Agent) []string {
	var found, checked []string
	for _, a := range clients {
		for _, destination := range []string{a.skills, a.legacySkills} {
			if destination == "" || slices.Contains(checked, destination) {
				continue
			}
			checked = append(checked, destination)
			if hasSkills(root, destination) {
				found = append(found, destination)
			}
		}
	}
	return found
}

func hasSkills(root *os.Root, destination string) bool {
	if !isDirectory(root, destination) {
		return false
	}
	files, _ := skillFiles(destination)
	return slices.ContainsFunc(files, func(file skillFile) bool {
		info, _ := checkPath(root, file.name, false, false, ui.Spanish)
		return info != nil
	})
}

// clearSkills removes the LiteSpec folders of a destination, keeping other skills.
func clearSkills(root *os.Root, destination string, lang ui.Language) (bool, error) {
	removed := false
	for _, folder := range skillFolders() {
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

// clearLegacySkills only visits a real directory. DAEX can leave .ade as a
// compatibility link to .daex, which is already handled at its current path.
func clearLegacySkills(root *os.Root, a Agent, lang ui.Language) (bool, error) {
	if a.legacySkills == "" || !isDirectory(root, a.legacySkills) {
		return false, nil
	}
	return clearSkills(root, a.legacySkills, lang)
}

// clearProfiles removes the LiteSpec subagent profiles of a client: every file
// named litespec-* in its profiles folder.
func clearProfiles(root *os.Root, a Agent) (int, error) {
	if a.profiles == "" || !isDirectory(root, a.profiles) {
		return 0, nil
	}
	entries, err := fs.ReadDir(root.FS(), a.profiles)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), "litespec-") || !entry.Type().IsRegular() {
			continue
		}
		if err := root.Remove(path.Join(a.profiles, entry.Name())); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}
