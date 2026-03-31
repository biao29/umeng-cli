package harness

// Agent represents a detected AI agent.
type Agent struct {
	Name         string
	Installed    bool
	SkillLinked  bool
	SkillPath    string
	Description  string
}

// DetectAll returns all detected agents.
func DetectAll() []Agent {
	var agents []Agent
	if a := DetectClaude(); a != nil {
		agents = append(agents, *a)
	}
	return agents
}

// SkillLocations returns available skill installation locations.
type SkillLocation struct {
	Label string
	Path  string
}

// AllSkillLocations returns all possible locations for skill installation.
func AllSkillLocations() []SkillLocation {
	return []SkillLocation{
		{Label: "Claude Code (Global)", Path: ClaudeGlobalSkillPath()},
		{Label: "Claude Code (Project)", Path: ".claude/skills/umeng/SKILL.md"},
	}
}
