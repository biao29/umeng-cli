package cache

import (
	"testing"

	"github.com/aspect-build/umeng-cli/internal/models"
)

func TestResolveAppKey_HexKey(t *testing.T) {
	key, ok := ResolveAppKey(nil, "56af57b0e0f55a3f2e00135d")
	if !ok || key != "56af57b0e0f55a3f2e00135d" {
		t.Errorf("hex key should pass through, got %q ok=%v", key, ok)
	}
}

func TestResolveAppKey_ExactName(t *testing.T) {
	apps := []models.AppInfo{
		{Appkey: "abc123", Name: "句读_iPhone"},
		{Appkey: "def456", Name: "句读_Android"},
	}
	key, ok := ResolveAppKey(apps, "句读_iPhone")
	if !ok || key != "abc123" {
		t.Errorf("exact name match failed, got %q ok=%v", key, ok)
	}
}

func TestResolveAppKey_SubstringMatch(t *testing.T) {
	apps := []models.AppInfo{
		{Appkey: "abc123", Name: "句读_iPhone"},
	}
	key, ok := ResolveAppKey(apps, "句读")
	if !ok || key != "abc123" {
		t.Errorf("substring match failed, got %q ok=%v", key, ok)
	}
}

func TestResolveAppKey_NotFound(t *testing.T) {
	apps := []models.AppInfo{
		{Appkey: "abc123", Name: "句读_iPhone"},
	}
	_, ok := ResolveAppKey(apps, "不存在的应用")
	if ok {
		t.Error("should not find non-existent app")
	}
}

func TestIsHex(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"abc123", true},
		{"ABC123", true},
		{"xyz", false},
		{"12345", true},
	}
	for _, tt := range tests {
		if got := isHex(tt.input); got != tt.want {
			t.Errorf("isHex(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}
