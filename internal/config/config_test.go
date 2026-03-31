package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad_Defaults(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("UMENG_API_KEY", "")
	t.Setenv("UMENG_API_SECURITY", "")
	cfg := Load("", "")
	if cfg.APIKey != "" {
		t.Errorf("APIKey should be empty by default, got %q", cfg.APIKey)
	}
}

func TestLoad_FlagOverride(t *testing.T) {
	cfg := Load("12345", "secret")
	if cfg.APIKey != "12345" {
		t.Errorf("APIKey = %q, want 12345", cfg.APIKey)
	}
	if cfg.APISecurity != "secret" {
		t.Errorf("APISecurity = %q, want secret", cfg.APISecurity)
	}
}

func TestLoad_EnvOverride(t *testing.T) {
	t.Setenv("UMENG_API_KEY", "env_key")
	t.Setenv("UMENG_API_SECURITY", "env_secret")
	cfg := Load("", "")
	if cfg.APIKey != "env_key" {
		t.Errorf("APIKey = %q, want env_key", cfg.APIKey)
	}
	if cfg.APISecurity != "env_secret" {
		t.Errorf("APISecurity = %q, want env_secret", cfg.APISecurity)
	}
}

func TestLoad_FlagBeatsEnv(t *testing.T) {
	t.Setenv("UMENG_API_KEY", "env_key")
	cfg := Load("flag_key", "")
	if cfg.APIKey != "flag_key" {
		t.Errorf("flag should override env, got %q", cfg.APIKey)
	}
}

func TestSave_And_Load(t *testing.T) {
	tmpDir := t.TempDir()
	origHome := os.Getenv("HOME")
	t.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", origHome)

	if err := Save("api_key", "test_key"); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	path := filepath.Join(tmpDir, globalConfigDir, globalConfigFile)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatalf("config file not created at %s", path)
	}

	cfg := &Config{}
	loadFile(path, cfg)
	if cfg.APIKey != "test_key" {
		t.Errorf("APIKey = %q, want test_key", cfg.APIKey)
	}
}

func TestSave_InvalidKey(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)
	if err := Save("invalid_key", "value"); err == nil {
		t.Error("expected error for invalid key")
	}
}
