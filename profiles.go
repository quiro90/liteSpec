package main

type agent struct {
	name   string
	skills string
	// profiles is where older LiteSpec versions wrote subagent profiles;
	// installing or uninstalling removes any litespec-* file left there.
	profiles string

	userSkills, userProfiles string
	legacyName, legacySkills string
}

// userSkills and userProfiles are relative to the user's home; an empty
// userSkills means the client has no known global skills folder.
var agents = []agent{
	{name: "Codex", skills: ".agents/skills", profiles: ".codex/agents", userSkills: ".agents/skills", userProfiles: ".codex/agents"},
	{name: "Claude Code", skills: ".claude/skills", profiles: ".claude/agents", userSkills: ".claude/skills", userProfiles: ".claude/agents"},
	{name: "GitHub Copilot", skills: ".github/skills", profiles: ".github/agents", userSkills: ".copilot/skills", userProfiles: ".copilot/agents"},
	{name: "Cursor", skills: ".cursor/skills", profiles: ".cursor/agents", userSkills: ".cursor/skills", userProfiles: ".cursor/agents"},
	{name: "OpenCode", skills: ".opencode/skills", profiles: ".opencode/agents", userSkills: ".config/opencode/skills", userProfiles: ".config/opencode/agents"},
	{name: "Qoder CLI", skills: ".qoder/skills", userSkills: ".qoder/skills"},
	{name: "Gemini CLI", skills: ".gemini/skills", profiles: ".gemini/agents", userSkills: ".gemini/skills", userProfiles: ".gemini/agents"},
	{name: "Antigravity", skills: ".agents/skills", profiles: ".agents/agents", userSkills: ".gemini/config/skills", userProfiles: ".gemini/config/agents"},
	{name: "Qwen Code", skills: ".qwen/skills", profiles: ".qwen/agents", userSkills: ".qwen/skills", userProfiles: ".qwen/agents"},
	{name: "Cline", skills: ".cline/skills", userSkills: ".cline/skills"},
	{name: "Devin Local", skills: ".devin/skills", userSkills: ".agents/skills"},
	{name: "DAEX", skills: ".daex/skills", userSkills: ".daex/skills", legacyName: "ADE", legacySkills: ".ade/skills"},
	{name: "Zed", skills: ".agents/skills", userSkills: ".agents/skills"},
	{name: "MiniMax Code", skills: ".minimax/skills", userSkills: ".agents/skills"},
	{name: "Pi", skills: ".pi/skills", userSkills: ".pi/agent/skills"},
}

// catalog returns the clients available in a scope, with their folders
// relative to that scope's root (the project or the user's home).
func catalog(s scope) []agent {
	if s != scopeUser {
		return agents
	}
	var available []agent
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

// withoutGlobalFolder names the clients that cannot be installed for the user.
func withoutGlobalFolder() []string {
	var names []string
	for _, a := range agents {
		if a.userSkills == "" {
			names = append(names, a.name)
		}
	}
	return names
}

type fileChange struct {
	name    string
	content []byte
	remove  bool
}
