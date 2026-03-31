package harness

import (
	"os"
	"os/exec"
	"path/filepath"
)

// DetectClaude checks if Claude Code is installed.
func DetectClaude() *Agent {
	agent := &Agent{
		Name:        "Claude Code",
		Description: "Anthropic Claude Code CLI",
	}

	// Check ~/.claude directory
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}

	claudeDir := filepath.Join(home, ".claude")
	if _, err := os.Stat(claudeDir); err == nil {
		agent.Installed = true
	}

	// Fallback: check binary on PATH
	if !agent.Installed {
		if _, err := exec.LookPath("claude"); err == nil {
			agent.Installed = true
		}
	}

	if !agent.Installed {
		return nil
	}

	// Check skill link
	skillPath := ClaudeGlobalSkillPath()
	if _, err := os.Stat(skillPath); err == nil {
		agent.SkillLinked = true
		agent.SkillPath = skillPath
	}

	return agent
}

// ClaudeGlobalSkillPath returns the global skill installation path for Claude Code.
func ClaudeGlobalSkillPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".claude", "skills", "umeng", "SKILL.md")
}
