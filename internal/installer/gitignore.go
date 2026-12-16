package installer

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/quiro90/liteSpec/internal/ui"
)

const gitignoreFile = ".gitignore"

// askGitignore returns the entries to exclude. It asks nothing when the
// project has no .gitignore.
func askGitignore(root *os.Root, t *ui.Terminal, destinations []string, executable string) ([]string, error) {
	info, err := root.Lstat(gitignoreFile)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && info.IsDir()) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if _, err := checkPath(root, gitignoreFile, false, false, t.Language); err != nil {
		return nil, err
	}

	skills := ignoredFolders(destinations)
	binary := executableInRoot(root, executable)

	fmt.Fprintln(t)
	fmt.Fprintln(t, t.Text("Skills de LiteSpec instaladas en", "LiteSpec skills installed in"))
	for _, destination := range destinations {
		fmt.Fprintln(t, "  • "+destination+"/")
	}
	if binary != "" {
		fmt.Fprintln(t, t.Text("Ejecutable en la raíz del proyecto", "Executable in the project root"))
		fmt.Fprintln(t, "  • "+binary)
	}

	// Each option of the menu with the entries it excludes.
	options := []string{t.Text("Conservar como está", "Leave unchanged")}
	entries := [][]string{nil}
	add := func(label string, excluded []string) {
		options, entries = append(options, label), append(entries, excluded)
	}
	both := append([]string{binary}, skills...)
	if binary != "" {
		add(t.Text("Excluir el ejecutable y las skills instaladas", "Ignore the executable and installed skills"), both)
		add(t.Text("Excluir solo el ejecutable", "Ignore only the executable"), []string{binary})
	}
	add(t.Text("Excluir solo las skills instaladas", "Ignore only the installed skills"), skills)
	if t.Interactive {
		choice, err := t.Choose(ui.Question{Title: t.Text("Actualizar .gitignore", "Update .gitignore"), Options: options})
		if err != nil {
			return nil, err
		}
		return entries[choice], nil
	}

	prompt := t.Text(
		"¿Qué excluir en .gitignore? [s] Skills instaladas | [Enter] Conservar",
		"What should .gitignore exclude? [y] Installed skills | [Enter] Keep",
	)
	if binary != "" {
		prompt = t.Text(
			"¿Qué excluir en .gitignore? [s] Ejecutable y skills | [i] Solo ejecutable | [c] Solo skills | [Enter] Conservar",
			"What should .gitignore exclude? [y] Executable and skills | [i] Executable only | [c] Skills only | [Enter] Keep",
		)
	}
	answer, err := t.Ask(prompt)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	switch strings.ToLower(answer) {
	case "s", "si", "sí", "y", "yes":
		if binary != "" {
			return both, nil
		}
		return skills, nil
	case "i", "ins":
		if binary != "" {
			return []string{binary}, nil
		}
	case "c":
		return skills, nil
	}
	return nil, nil
}

// executableInRoot returns the file name of the running installer when it is
// directly in the root, or "".
func executableInRoot(root *os.Root, executable string) string {
	resolved, err := filepath.EvalSymlinks(executable)
	if err != nil {
		return ""
	}
	relative, err := filepath.Rel(root.Name(), resolved)
	if err != nil || !filepath.IsLocal(relative) || filepath.Base(relative) != relative ||
		strings.ContainsAny(relative, "\r\n") {
		return ""
	}
	return relative
}

var gitignoreEscapes = strings.NewReplacer("\\", "\\\\", "*", "\\*", "?", "\\?", "[", "\\[", "]", "\\]", " ", "\\ ")

// updateGitignore appends the entries that are not ignored yet, keeping the
// line endings of the file, and returns how many it added.
func updateGitignore(root *os.Root, entries []string, lang ui.Language) (int, error) {
	info, err := checkPath(root, gitignoreFile, false, false, lang)
	if err != nil || info == nil {
		return 0, err
	}
	data, err := root.ReadFile(gitignoreFile)
	if err != nil {
		return 0, err
	}
	original := string(data)
	newline := "\n"
	if strings.Contains(original, "\r\n") {
		newline = "\r\n"
	}

	var additions []string
	for _, entry := range entries {
		rule := gitignoreEscapes.Replace(entry)
		if !alreadyIgnored(root.Name(), entry, rule, original) {
			additions = append(additions, "/"+rule)
		}
	}
	if len(additions) == 0 {
		return 0, nil
	}
	if original != "" && !strings.HasSuffix(original, "\n") {
		original += newline
	}
	updated := original + strings.Join(additions, newline) + newline
	if err := replaceFile(root, gitignoreFile, []byte(updated), info, lang); err != nil {
		return 0, fmt.Errorf(lang.Text("no se pudieron agregar las exclusiones: %w", "could not add the exclusions: %w"), err)
	}
	return len(additions), nil
}

func alreadyIgnored(project, entry, escaped, existing string) bool {
	err := exec.Command("git", "-C", project, "check-ignore", "--no-index", "-q", "--", entry).Run()
	if err == nil {
		return true
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return false
	}

	// When Git or a repository is unavailable, honor literal rules and parents.
	ignored := false
	for line := range strings.SplitSeq(strings.TrimPrefix(existing, "\uFEFF"), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		negated := strings.HasPrefix(line, "!")
		rule := strings.Trim(strings.TrimPrefix(line, "!"), "/")
		if rule != "" && (strings.TrimSuffix(escaped, "/") == rule || strings.HasPrefix(escaped, rule+"/")) {
			ignored = !negated
		}
	}
	return ignored
}
