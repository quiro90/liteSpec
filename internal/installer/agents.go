package installer

// Scope is where the skills are installed: one project or every project of the user.
type Scope string

const (
	ScopeProject Scope = "project"
	ScopeUser    Scope = "user"
)

// Agent is a client that can load skills. Its folders are relative to the root
// of the scope it was taken from (see Catalog).
type Agent struct {
	Name   string
	skills string
	// profiles is where older LiteSpec versions wrote subagent profiles;
	// installing or uninstalling removes any litespec-* file left there.
	profiles string

	userSkills, userProfiles string
	legacyName, legacySkills string
}

// userSkills and userProfiles are relative to the user's home; an empty
// userSkills means the client has no known global skills folder.
var agents = []Agent{
	{Name: "Codex", skills: ".agents/skills", profiles: ".codex/agents", userSkills: ".agents/skills", userProfiles: ".codex/agents"},
	{Name: "Claude Code", skills: ".claude/skills", profiles: ".claude/agents", userSkills: ".claude/skills", userProfiles: ".claude/agents"},
	{Name: "GitHub Copilot", skills: ".github/skills", profiles: ".github/agents", userSkills: ".copilot/skills", userProfiles: ".copilot/agents"},
	{Name: "Cursor", skills: ".cursor/skills", profiles: ".cursor/agents", userSkills: ".cursor/skills", userProfiles: ".cursor/agents"},
	{Name: "OpenCode", skills: ".opencode/skills", profiles: ".opencode/agents", userSkills: ".config/opencode/skills", userProfiles: ".config/opencode/agents"},
	{Name: "Qoder CLI", skills: ".qoder/skills", userSkills: ".qoder/skills"},
	{Name: "Gemini CLI", skills: ".gemini/skills", profiles: ".gemini/agents", userSkills: ".gemini/skills", userProfiles: ".gemini/agents"},
	{Name: "Antigravity", skills: ".agents/skills", profiles: ".agents/agents", userSkills: ".gemini/config/skills", userProfiles: ".gemini/config/agents"},
	{Name: "Qwen Code", skills: ".qwen/skills", profiles: ".qwen/agents", userSkills: ".qwen/skills", userProfiles: ".qwen/agents"},
	{Name: "Cline", skills: ".cline/skills", userSkills: ".cline/skills"},
	{Name: "Devin Local", skills: ".devin/skills", userSkills: ".agents/skills"},
	{Name: "DAEX", skills: ".daex/skills", userSkills: ".daex/skills", legacyName: "ADE", legacySkills: ".ade/skills"},
	{Name: "Zed", skills: ".agents/skills", userSkills: ".agents/skills"},
	{Name: "MiniMax Code", skills: ".minimax/skills", userSkills: ".agents/skills"},
	{Name: "Pi", skills: ".pi/skills", userSkills: ".pi/agent/skills"},
}

// Catalog returns the clients available in a scope, with their folders
// relative to that scope's root (the project or the user's home).
func Catalog(scope Scope) []Agent {
	if scope != ScopeUser {
		return agents
	}
	var available []Agent
	for _, a := range agents {
		if a.userSkills == "" {
			continue
		}
		a.skills, a.profiles = a.userSkills, a.userProfiles
		a.legacyName, a.legacySkills = "", ""
		available = append(available, a)
	}
	return available
}

// WithoutGlobalFolder names the clients that cannot be installed for the user.
func WithoutGlobalFolder() []string {
	var names []string
	for _, a := range agents {
		if a.userSkills == "" {
			names = append(names, a.Name)
		}
	}
	return names
}

// Names lists the names of the clients.
func Names(clients []Agent) []string {
	names := make([]string, len(clients))
	for i, a := range clients {
		names[i] = a.Name
	}
	return names
}
