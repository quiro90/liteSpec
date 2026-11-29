package main

import (
	"bytes"
	"strings"
	"testing"
)

// withHome points the user's home at an empty folder for one test.
func withHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	previous := userHome
	userHome = func() (string, error) { return home, nil }
	t.Cleanup(func() { userHome = previous })
	return home
}

func runInstaller(t *testing.T, input string, args ...string) string {
	t.Helper()
	var output bytes.Buffer
	if err := run(append([]string{"init"}, args...), strings.NewReader(input), &output, ""); err != nil {
		t.Fatalf("%v\n%s", err, output.String())
	}
	return output.String()
}

func TestGlobalInstallUsesTheUserFolders(t *testing.T) {
	home := withHome(t)
	output := runInstaller(t, "2\n", "--global")
	if !strings.Contains(output, "Sin carpeta global conocida (instalalos por proyecto): ADE.") || strings.Contains(output, "ADE  ") {
		t.Fatalf("ADE has no global folder and should not be offered:\n%s", output)
	}
	readProject(t, home, ".claude/skills/litespec-explore/SKILL.md")
	expectMissing(t, home, ".claude/agents")
	if !strings.Contains(readProject(t, home, registryFile), `"scope": "user"`) {
		t.Fatal("the global installation was not registered")
	}
	expectMissing(t, home, installLock)
	expectMissing(t, home, ".gitignore")
	if strings.Contains(output, ".gitignore") {
		t.Fatalf("a global installation does not touch .gitignore:\n%s", output)
	}

	// Copilot installs into its own global folders.
	runInstaller(t, "2,3\n", "--global")
	readProject(t, home, ".copilot/skills/litespec-apply/SKILL.md")
}

func TestDetectsBothScopesAndMarksInstalledAgents(t *testing.T) {
	home := withHome(t)
	project := t.TempDir()
	runInstaller(t, "2\n", "--global")
	runInstaller(t, "2,4\n", "--project", project)

	output := runInstaller(t, "\n\n", "--project", project)
	for _, message := range []string{
		"Instalación global (todos tus proyectos): Claude Code.",
		"Este proyecto: Claude Code, Cursor (.claude/skills/, .cursor/skills/).",
		"Proyectos con LiteSpec registrados: 1.",
		"el agente puede ver las dos",
		"[Enter = 2,4]",
		"Claude Code ✓ instalado [global]",
	} {
		if !strings.Contains(output, message) {
			t.Errorf("missing %q in output:\n%s", message, output)
		}
	}
	if strings.Count(readProject(t, home, registryFile), `"scope"`) != 2 {
		t.Fatal("reinstalling should update the registry entry, not add one")
	}
}

func TestScopeMenuUninstallsEverythingDetected(t *testing.T) {
	home := withHome(t)
	project, other := t.TempDir(), t.TempDir()
	runInstaller(t, "2\n", "--global")
	saveProject(t, home, ".claude/agents/litespec-easy.md", "profile from an older version")
	runInstaller(t, "1,6\n", "--project", other)
	saveProject(t, other, ".litespec/specs/feature/spec.md", "user data")
	saveProject(t, other, ".agents/skills/my-skill/SKILL.md", "other skill")
	runInstaller(t, "2\n", "--project", project)

	// Without --project or --global the installer asks for the scope.
	t.Chdir(project)
	output := runInstaller(t, "3\n2\n")
	if !strings.Contains(output, "3) Desinstalar de todos los lugares detectados") {
		t.Fatalf("the uninstall option should be offered:\n%s", output)
	}
	for _, root := range []string{home, project, other} {
		for _, name := range []string{".claude/skills/litespec-explore", ".agents/skills/litespec-shared", ".qoder/skills/litespec-apply", ".claude/agents/litespec-easy.md"} {
			expectMissing(t, root, name)
		}
	}
	if readProject(t, other, ".litespec/specs/feature/spec.md") != "user data" ||
		readProject(t, other, ".agents/skills/my-skill/SKILL.md") != "other skill" {
		t.Fatal("uninstalling must keep project data and other skills")
	}
	expectMissing(t, home, registryFile)

	output = runInstaller(t, "1\n2\n")
	if !strings.Contains(output, "No se detectaron instalaciones de LiteSpec.") || strings.Contains(output, "3) Desinstalar") {
		t.Fatalf("after uninstalling nothing should be detected:\n%s", output)
	}
}

func TestUninstallReportsMissingProjects(t *testing.T) {
	home := withHome(t)
	project := t.TempDir()
	reg := registry{}
	reg.record(scopeProject, project+"-gone", []string{"Claude Code"})
	if err := writeRegistry(home, reg); err != nil {
		t.Fatal(err)
	}
	output := runInstaller(t, "2\n", "--project", project, "--uninstall")
	if !strings.Contains(output, "-gone; se quita del registro.") {
		t.Fatalf("a missing project should be reported:\n%s", output)
	}
	expectMissing(t, home, registryFile)
}
