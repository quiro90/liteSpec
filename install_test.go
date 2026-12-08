package main

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// TestMain keeps the installation registry out of the real home folder.
func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", "litespec-home-")
	if err != nil {
		panic(err)
	}
	userHome = func() (string, error) { return home, nil }
	code := m.Run()
	os.RemoveAll(home)
	os.Exit(code)
}

func invoke(t *testing.T, project, executable, input string) string {
	t.Helper()
	var output bytes.Buffer
	err := run([]string{"init", "--project", project}, strings.NewReader(input), &output, executable)
	if err != nil {
		t.Fatalf("%v\n%s", err, output.String())
	}
	return output.String()
}

func readProject(t *testing.T, project, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(project, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func expectMissing(t *testing.T, project, name string) {
	t.Helper()
	if _, err := os.Lstat(filepath.Join(project, name)); !os.IsNotExist(err) {
		t.Fatalf("expected %s to be absent, got %v", name, err)
	}
}

func saveProject(t *testing.T, project, name, content string) {
	t.Helper()
	target := filepath.Join(project, name)
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestInstallsEmbeddedSkillsForAllAgents(t *testing.T) {
	destinations := []string{
		".agents", ".claude", ".github", ".cursor", ".opencode", ".qoder", ".gemini", ".agents",
		".qwen", ".cline", ".devin", ".daex", ".agents", ".minimax", ".pi",
	}
	for index, destination := range destinations {
		t.Run(fmt.Sprint(index+1), func(t *testing.T) {
			project := t.TempDir()
			input := fmt.Sprintf("%d\n", index+1)
			saveProject(t, project, ".litespec/docs/notes.md", "project notes")
			saveProject(t, project, destination+"/skills/litespec-explore/extra.md", "stale file")
			saveProject(t, project, destination+"/skills/my-skill/SKILL.md", "personal notes")
			output := invoke(t, project, "", input)
			if !strings.Contains(output, "Agente: "+agents[index].name+"\n") || strings.Contains(output, "Modo") {
				t.Fatal(output)
			}
			if strings.Contains(output, "✓ instalado") {
				t.Fatalf("project notes or other skills should not trigger a reinstall notice:\n%s", output)
			}
			count := 0
			err := fs.WalkDir(packageFiles, sourceTree, func(name string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				expected, err := packageFiles.ReadFile(name)
				if err != nil {
					return err
				}
				actual := readProject(t, project, destination+"/skills/"+strings.TrimPrefix(name, sourceTree+"/"))
				if actual != string(expected) {
					t.Errorf("installed file differs from embedded file: %s", name)
				}
				count++
				return nil
			})
			if err != nil || count < 12 {
				t.Fatalf("expected all packaged files, got %d: %v", count, err)
			}
			if readProject(t, project, ".litespec/docs/notes.md") != "project notes" ||
				readProject(t, project, destination+"/skills/my-skill/SKILL.md") != "personal notes" {
				t.Fatal("project files were modified")
			}
			expectMissing(t, project, destination+"/skills/litespec-explore/extra.md")
			expectMissing(t, project, sourceTree)
			expectMissing(t, project, ".gitignore")
			expectMissing(t, project, installLock)
		})
	}
}

func TestInstallerShowsVersionAndExistingInstallBeforeMenu(t *testing.T) {
	project := t.TempDir()
	existing := []string{
		".agents/skills/litespec-explore/SKILL.md",
		".claude/skills/litespec-shared/protocol.md",
	}
	for _, file := range existing {
		saveProject(t, project, file, "previous installation")
	}
	var output bytes.Buffer
	err := run([]string{"--version"}, strings.NewReader(""), &output, "")
	if err != nil || strings.TrimSpace(output.String()) != version {
		t.Fatalf("unexpected version: %q (%v)", output.String(), err)
	}

	output.Reset()
	err = run([]string{"init", "--project", project}, strings.NewReader(""), &output, "")
	if err == nil {
		t.Fatal("expected cancellation at the agent prompt")
	}
	display := output.String()
	notice := strings.Index(display, "Este proyecto: Codex, Claude Code (.agents/skills/, .claude/skills/).")
	menu := strings.Index(display, "1) Codex")
	if !strings.HasPrefix(display, "LiteSpec "+version+" - proyecto: ") || notice < 0 || menu < notice {
		t.Fatalf("expected version and a single notice listing both destinations before the menu:\n%s", display)
	}
	for _, file := range existing {
		if readProject(t, project, file) != "previous installation" {
			t.Fatal("showing the notice should not modify an existing installation")
		}
	}
}

func TestNumberedEnglishInstaller(t *testing.T) {
	project := t.TempDir()
	saveProject(t, project, ".gitignore", "# existing rule\n")
	var output bytes.Buffer
	input := strings.NewReader("1\ny\n")
	err := run([]string{"init", "--project", project, "--plain", "--lang", "en"}, input, &output, "")
	if err != nil {
		t.Fatalf("%v\n%s", err, output.String())
	}
	for _, message := range []string{"This project: not installed.", "Agent: Codex\n", "7 rules added."} {
		if !strings.Contains(output.String(), message) {
			t.Errorf("missing %q in output:\n%s", message, output.String())
		}
	}
	if strings.Contains(output.String(), "\x1b") || strings.Contains(output.String(), "Idioma / Language") {
		t.Fatalf("plain mode should use the original input sequence:\n%s", output.String())
	}
	expectMissing(t, project, ".codex/agents")
}

func TestArrowSelectorUsesTheHighlightedOption(t *testing.T) {
	for _, test := range []struct {
		name    string
		opening bool
	}{
		{"standard menu", false},
		{"opening animation", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			input, keys := io.Pipe()
			defer input.Close()
			seen := make(chan struct{})
			output := &menuTestOutput{hint: "Menu description", seen: seen}
			go func() {
				defer keys.Close()
				select {
				case <-seen:
				case <-time.After(3 * time.Second):
				}
				_, _ = io.WriteString(keys, "\x1b[B\r")
			}()
			menu := terminal{
				language: english, in: input, out: output, interactive: true, opening: test.opening,
				renderer: lipgloss.NewRenderer(output, termenv.WithProfile(termenv.TrueColor)),
			}
			selected, err := menu.choose("Idioma / Language", "Menu description", "", []string{"Español", "English"}, 0, "")
			if err != nil || selected != 1 || !strings.Contains(output.String(), "Menu description") ||
				!strings.Contains(output.String(), "Español") || !strings.Contains(output.String(), "English") {
				t.Fatalf("down and Enter selected %d, expected English: %v\n%s", selected, err, output.String())
			}
		})
	}
}

type menuTestOutput struct {
	bytes.Buffer
	hint string
	seen chan struct{}
}

func (out *menuTestOutput) Write(data []byte) (int, error) {
	n, err := out.Buffer.Write(data)
	if out.seen != nil && strings.Contains(out.String(), out.hint) {
		close(out.seen)
		out.seen = nil
	}
	return n, err
}

func TestAgentMultiSelectUsesSpaceInBothLanguages(t *testing.T) {
	for _, test := range []struct {
		lang    language
		opening bool
		hint    string
	}{
		{spanish, false, "[Espacio] Marcar"},
		{english, true, "[Space] Mark"},
	} {
		t.Run(string(test.lang), func(t *testing.T) {
			input, keys := io.Pipe()
			defer input.Close()
			seen := make(chan struct{})
			output := &menuTestOutput{hint: test.hint, seen: seen}
			go func() {
				defer keys.Close()
				select {
				case <-seen:
				case <-time.After(3 * time.Second):
				}
				_, _ = io.WriteString(keys, "\r \x1b[B\x1b[B \r")
			}()
			menu := terminal{
				language: test.lang, interactive: true, opening: test.opening,
				in: input, out: output,
				renderer: lipgloss.NewRenderer(output, termenv.WithProfile(termenv.TrueColor)),
			}
			selected, err := menu.chooseAgents([]string{"Codex", "Claude Code", "Zed"}, nil)
			if err != nil || !slices.Equal(selected, []int{0, 2}) || !strings.Contains(output.String(), test.hint) {
				t.Fatalf("selected %v, expected Codex and Zed with hint %q: %v\n%s", selected, test.hint, err, output.String())
			}
		})
	}
}

func TestAgentMultiSelectStartsWithInstalledAgents(t *testing.T) {
	input, keys := io.Pipe()
	defer input.Close()
	seen := make(chan struct{})
	output := &menuTestOutput{hint: "[Espacio] Marcar", seen: seen}
	go func() {
		defer keys.Close()
		select {
		case <-seen:
		case <-time.After(3 * time.Second):
		}
		_, _ = io.WriteString(keys, "\r")
	}()
	menu := terminal{
		language: spanish, interactive: true, in: input, out: output,
		renderer: lipgloss.NewRenderer(output, termenv.WithProfile(termenv.TrueColor)),
	}
	selected, err := menu.chooseAgents([]string{"Codex", "Claude Code", "Zed"}, []int{1})
	if err != nil || !slices.Equal(selected, []int{1}) || !strings.Contains(output.String(), "[✓]") {
		t.Fatalf("Enter should keep the installed agent marked, got %v: %v\n%s", selected, err, output.String())
	}
}

func TestInstallsMultipleAgentsWithOneGitignorePrompt(t *testing.T) {
	t.Setenv("GIT_DIR", filepath.Join(t.TempDir(), "missing"))
	project := t.TempDir()
	saveProject(t, project, ".gitignore", "# existing rule\n")
	saveProject(t, project, ".cursor/skills/litespec-explore/SKILL.md", "previous install")
	output := invoke(t, project, "", "13, 1, 2, 13\ns\n")
	ignorePrompt := "¿Qué excluir en .gitignore?"
	for _, message := range []string{"Agente: Codex\n", "Agente: Claude Code\n", "Agente: Zed\n"} {
		summary := strings.Index(output, message)
		if summary < 0 || summary > strings.Index(output, ignorePrompt) {
			t.Fatalf("expected %q before the .gitignore prompt:\n%s", message, output)
		}
	}
	if strings.Count(output, ignorePrompt) != 1 || strings.Count(output, "  • .agents/skills/\n") != 1 {
		t.Fatalf("expected one prompt with each destination listed once:\n%s", output)
	}
	readProject(t, project, ".agents/skills/litespec-explore/SKILL.md")
	readProject(t, project, ".claude/skills/litespec-explore/SKILL.md")
	expectMissing(t, project, ".claude/agents")
	expectMissing(t, project, ".codex/agents")
	ignored := readProject(t, project, ".gitignore")
	if strings.Count(ignored, "/.agents/skills/litespec-explore/\n") != 1 ||
		strings.Count(ignored, "/.claude/skills/litespec-explore/\n") != 1 || strings.Contains(ignored, ".cursor/") {
		t.Fatalf("expected ignore rules only for the selected destinations:\n%s", ignored)
	}
}

func TestAntigravitySharesSkillsWithCodex(t *testing.T) {
	project := t.TempDir()
	invoke(t, project, "", "1,8\n")
	// Adding Zed keeps the installed agents marked.
	output := invoke(t, project, "", "1,8,13\n")
	if !strings.Contains(output, "[Enter = 1,8]") {
		t.Fatalf("installed agents should come marked:\n%s", output)
	}
	// Unmarking Antigravity and Zed keeps the folder Codex still uses.
	invoke(t, project, "", "1\n")
	readProject(t, project, ".agents/skills/litespec-explore/SKILL.md")
	invoke(t, project, "", "8\n")
	readProject(t, project, ".agents/skills/litespec-explore/SKILL.md")
}

// Older versions wrote subagent profiles and delegation rules; no packaged
// file may refer to them again.
func TestSkillsHaveNoDelegation(t *testing.T) {
	err := fs.WalkDir(packageFiles, sourceTree, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := packageFiles.ReadFile(name)
		if err != nil {
			return err
		}
		text := strings.ToLower(string(data))
		for _, word := range []string{"adaptive", "delegat", "executor", "worker", "subagent", "litespec-medium", "litespec-easy", "execution:"} {
			if strings.Contains(text, word) {
				t.Errorf("%s mentions %q", name, word)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestReinstallStartsFromScratch(t *testing.T) {
	project := t.TempDir()
	invoke(t, project, "", "2\n")
	// Files left by older versions, including the removed Adaptive mode.
	stale := []string{
		".claude/agents/litespec-old.md",
		".claude/agents/litespec-easy.md",
		".claude/agents/litespec-medium.md",
		".claude/skills/litespec-shared/old.md",
		".claude/skills/litespec-shared/delegation.md",
		".claude/skills/litespec-shared/executor.md",
		".claude/skills/litespec-shared/adaptive-active.md",
	}
	for _, name := range stale {
		saveProject(t, project, name, "previous version")
	}
	saveProject(t, project, ".claude/agents/unrelated.md", "other profile")
	saveProject(t, project, ".claude/skills/my-skill/SKILL.md", "other skill")
	invoke(t, project, "", "\n")
	for _, name := range stale {
		expectMissing(t, project, name)
	}
	readProject(t, project, ".claude/skills/litespec-shared/protocol.md")
	if readProject(t, project, ".claude/agents/unrelated.md") != "other profile" ||
		readProject(t, project, ".claude/skills/my-skill/SKILL.md") != "other skill" {
		t.Fatal("files that are not LiteSpec's were changed")
	}
}

func TestPreflightPreservesExistingFiles(t *testing.T) {
	invalidAgent := len(catalog(scopeProject)) + 1
	for _, test := range []struct {
		name, input, conflict string
	}{
		{"invalid agent", fmt.Sprintf("%d\n", invalidAgent), ""},
		{"invalid multi-agent selection", fmt.Sprintf("1,%d\n", invalidAgent), ""},
		{"cancelled", "", ""},
		{"skill conflict", "1\n", ".agents/skills/litespec-verify/SKILL.md/keep"},
		{"skill conflict on second agent", "1,6\n", ".qoder/skills/litespec-verify/SKILL.md/keep"},
		{"data conflict", "1\n", ".litespec"},
	} {
		t.Run(test.name, func(t *testing.T) {
			project := t.TempDir()
			skill := ".agents/skills/litespec-explore/SKILL.md"
			saveProject(t, project, skill, "previous skill")
			if test.conflict != "" {
				saveProject(t, project, test.conflict, "preserve me")
			}
			var output bytes.Buffer
			err := run([]string{"init", "--project", project}, strings.NewReader(test.input), &output, "")
			if err == nil || readProject(t, project, skill) != "previous skill" {
				t.Fatalf("expected preflight failure without replacement: %v\n%s", err, output.String())
			}
			if test.conflict != "" && readProject(t, project, test.conflict) != "preserve me" {
				t.Fatal("conflicting file was changed")
			}
			expectMissing(t, project, installLock)
		})
	}
}

func TestRejectsDestinationLink(t *testing.T) {
	project, outside := t.TempDir(), t.TempDir()
	link := filepath.Join(project, ".agents")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symbolic links unavailable: %v", err)
	}
	var output bytes.Buffer
	err := run([]string{"init", "--project", project}, strings.NewReader("1\n"), &output, "")
	if err == nil || !strings.Contains(err.Error(), "enlaces") {
		t.Fatalf("expected a destination link error, got %v", err)
	}
	expectMissing(t, outside, "skills")
	expectMissing(t, project, ".litespec")
}

func TestGitignoreOptions(t *testing.T) {
	t.Setenv("GIT_DIR", filepath.Join(t.TempDir(), "missing"))
	for _, test := range []struct {
		name, answer string
		local        bool
		wantExe      bool
		wantSkills   bool
	}{
		{"skills only with external binary", "sí", false, false, true},
		{"skills only with local binary", "c", true, false, true},
		{"binary only", "ins", true, true, false},
		{"binary and skills", "yes", true, true, true},
		{"keep", "", true, false, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			project := t.TempDir()
			executable := filepath.Join(t.TempDir(), "litespec.exe")
			if test.local {
				executable = filepath.Join(project, "lite spec[1].exe")
				saveProject(t, project, filepath.Base(executable), "downloaded")
			}
			original := "# user rule\r\n/.unrelated/\r\nlast"
			saveProject(t, project, ".gitignore", original)
			input := "1\n" + test.answer + "\n"
			invoke(t, project, executable, input)
			ignored := readProject(t, project, ".gitignore")
			if !strings.HasPrefix(ignored, original) || strings.Contains(strings.ReplaceAll(ignored, "\r\n", ""), "\n") ||
				strings.Contains(ignored, `/lite\ spec\[1\].exe`) != test.wantExe ||
				strings.Contains(ignored, "/.agents/skills/litespec-explore/") != test.wantSkills {
				t.Fatalf("unexpected .gitignore: %q", ignored)
			}
			invoke(t, project, executable, input)
			if readProject(t, project, ".gitignore") != ignored {
				t.Fatal("reinstall duplicated ignore rules")
			}
			if test.local && readProject(t, project, filepath.Base(executable)) != "downloaded" {
				t.Fatal("the reusable executable should be kept")
			}
		})
	}
}
