package auth

import (
	"github.com/aspect-build/umeng-cli/internal/config"
	clierr "github.com/aspect-build/umeng-cli/internal/errors"
)

// Credentials holds Umeng API authentication.
type Credentials struct {
	APIKey      string
	APISecurity string
}

// Resolve resolves credentials with precedence: flags > env > config.
func Resolve(flagAPIKey, flagAPISecurity string) (*Credentials, error) {
	cfg := config.Load(flagAPIKey, flagAPISecurity)

	if cfg.APIKey == "" {
		return nil, clierr.NewAuthError("未配置 API Key")
	}
	if cfg.APISecurity == "" {
		return nil, clierr.NewAuthError("未配置 API Security")
	}

	return &Credentials{
		APIKey:      cfg.APIKey,
		APISecurity: cfg.APISecurity,
	}, nil
}
