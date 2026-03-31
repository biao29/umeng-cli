package cache

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/aspect-build/umeng-cli/internal/config"
	"github.com/aspect-build/umeng-cli/internal/models"
)

const (
	cacheFile = "apps.json"
	cacheTTL  = 24 * time.Hour
)

type cacheData struct {
	Apps      []models.AppInfo `json:"apps"`
	UpdatedAt time.Time        `json:"updated_at"`
}

func cachePath() string {
	dir := config.GlobalConfigDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, cacheFile)
}

// Load reads cached app list. Returns nil if cache is missing or expired.
func Load() []models.AppInfo {
	path := cachePath()
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var cache cacheData
	if err := json.Unmarshal(data, &cache); err != nil {
		return nil
	}
	if time.Since(cache.UpdatedAt) > cacheTTL {
		return nil
	}
	return cache.Apps
}

// Save writes app list to cache.
func Save(apps []models.AppInfo) {
	path := cachePath()
	if path == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	data, err := json.Marshal(cacheData{Apps: apps, UpdatedAt: time.Now()})
	if err != nil {
		return
	}
	_ = os.WriteFile(path, data, 0o600)
}

// Invalidate removes the cache file.
func Invalidate() {
	path := cachePath()
	if path != "" {
		_ = os.Remove(path)
	}
}

// ResolveAppKey resolves a name-or-key to an appkey using cached app list.
// If input looks like an appkey (hex string), returns it as-is.
// Otherwise, searches by name with priority: exact > exact+suffix > substring.
// Skips mini_wechat apps in substring matching to avoid false matches.
func ResolveAppKey(apps []models.AppInfo, nameOrKey string) (string, bool) {
	// If it looks like an appkey (24+ hex chars), use as-is
	if len(nameOrKey) >= 20 && isHex(nameOrKey) {
		return nameOrKey, true
	}

	lower := strings.ToLower(nameOrKey)

	// 1. Exact match
	for _, app := range apps {
		if strings.ToLower(app.Name) == lower {
			return app.Appkey, true
		}
	}

	// 2. Match with platform suffix (e.g., "句读" matches "句读_Android")
	// Prefer non-mini_wechat platforms
	for _, app := range apps {
		if app.Platform == "mini_wechat" {
			continue
		}
		normalized := strings.ToLower(normalizeAppName(app.Name))
		if normalized == lower {
			return app.Appkey, true
		}
	}

	// 3. Substring match (skip mini_wechat)
	for _, app := range apps {
		if app.Platform == "mini_wechat" {
			continue
		}
		if strings.Contains(strings.ToLower(app.Name), lower) {
			return app.Appkey, true
		}
	}

	// 4. Fallback: substring match including mini_wechat
	for _, app := range apps {
		if strings.Contains(strings.ToLower(app.Name), lower) {
			return app.Appkey, true
		}
	}

	return "", false
}

// normalizeAppName strips platform suffixes like _iPhone, _Android.
func normalizeAppName(name string) string {
	for _, s := range []string{"_iPhone", "_Android", "_iphone", "_android"} {
		if strings.HasSuffix(name, s) {
			return name[:len(name)-len(s)]
		}
	}
	return name
}

func isHex(s string) bool {
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}
