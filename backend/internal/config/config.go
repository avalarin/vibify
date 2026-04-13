package config

import (
	"os"
	"strings"
)

type Config struct {
	DBUrl                  string
	PublicBaseURL          string
	AdminPassword          string
	AdminPasswordIsDefault bool
	Port                   string
}

func Load() *Config {
	cfg := &Config{
		DBUrl:         os.Getenv("DB_URL"),
		PublicBaseURL: os.Getenv("PUBLIC_BASE_URL"),
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
		Port:          os.Getenv("PORT"),
	}
	if cfg.AdminPassword == "" {
		cfg.AdminPassword = "admin"
		cfg.AdminPasswordIsDefault = true
	}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	if cfg.PublicBaseURL == "" {
		cfg.PublicBaseURL = "http://localhost:8080"
	}
	return cfg
}

// IsHTTPS reports whether the public base URL uses HTTPS.
// Used to set the Secure flag on session cookies.
func (c *Config) IsHTTPS() bool {
	return strings.HasPrefix(c.PublicBaseURL, "https://")
}
