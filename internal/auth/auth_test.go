package auth

import (
	"testing"
)

func TestResolve_Flags(t *testing.T) {
	creds, err := Resolve("12345", "secret")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if creds.APIKey != "12345" {
		t.Errorf("APIKey = %q, want 12345", creds.APIKey)
	}
	if creds.APISecurity != "secret" {
		t.Errorf("APISecurity = %q, want secret", creds.APISecurity)
	}
}

func TestResolve_Env(t *testing.T) {
	t.Setenv("UMENG_API_KEY", "env_key")
	t.Setenv("UMENG_API_SECURITY", "env_secret")
	creds, err := Resolve("", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if creds.APIKey != "env_key" {
		t.Errorf("APIKey = %q, want env_key", creds.APIKey)
	}
}

func TestResolve_MissingKey(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("UMENG_API_KEY", "")
	t.Setenv("UMENG_API_SECURITY", "")
	_, err := Resolve("", "")
	if err == nil {
		t.Fatal("expected error for missing credentials")
	}
}

func TestResolve_FlagBeatsEnv(t *testing.T) {
	t.Setenv("UMENG_API_KEY", "env_key")
	t.Setenv("UMENG_API_SECURITY", "env_secret")
	creds, err := Resolve("flag_key", "flag_secret")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if creds.APIKey != "flag_key" {
		t.Errorf("flag should override env, got %q", creds.APIKey)
	}
}
