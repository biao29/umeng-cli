package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const (
	globalConfigDir  = ".config/umeng"
	globalConfigFile = "config.yaml"
	localConfigFile  = ".umeng.yaml"
)

type Config struct {
	APIKey      string `yaml:"api_key" json:"api_key"`
	APISecurity string `yaml:"api_security" json:"api_security"`
	DefaultApp  string `yaml:"default_app,omitempty" json:"default_app,omitempty"`
}

// Load resolves config with precedence: flags > env > local > global > defaults.
func Load(flagAPIKey, flagAPISecurity string) *Config {
	cfg := &Config{}

	// Global config
	if dir := GlobalConfigDir(); dir != "" {
		loadFile(filepath.Join(dir, globalConfigFile), cfg)
	}

	// Local config (walk up)
	if path := findLocalConfig(); path != "" {
		loadFile(path, cfg)
	}

	// Environment variables
	if v := os.Getenv("UMENG_API_KEY"); v != "" {
		cfg.APIKey = v
	}
	if v := os.Getenv("UMENG_API_SECURITY"); v != "" {
		cfg.APISecurity = v
	}

	// Flags (highest priority)
	if flagAPIKey != "" {
		cfg.APIKey = flagAPIKey
	}
	if flagAPISecurity != "" {
		cfg.APISecurity = flagAPISecurity
	}

	return cfg
}

// GlobalConfigDir returns ~/.config/umeng.
func GlobalConfigDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, globalConfigDir)
}

// Save persists a key-value pair to the global config file.
func Save(key, value string) error {
	dir := GlobalConfigDir()
	if dir == "" {
		return os.ErrNotExist
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	path := filepath.Join(dir, globalConfigFile)
	cfg := &Config{}
	loadFile(path, cfg)

	switch key {
	case "api_key":
		cfg.APIKey = value
	case "api_security":
		cfg.APISecurity = value
	case "default_app":
		cfg.DefaultApp = value
	default:
		return &os.PathError{Op: "set", Path: key, Err: os.ErrInvalid}
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func loadFile(path string, cfg *Config) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		fmt.Fprintf(os.Stderr, "警告: 配置文件 %s 格式错误: %v\n", path, err)
	}
}

func findLocalConfig() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	for {
		path := filepath.Join(dir, localConfigFile)
		if _, err := os.Stat(path); err == nil {
			return path
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}
