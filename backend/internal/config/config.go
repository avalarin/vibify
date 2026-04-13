package config

import (
	"os"
	"strings"
)

type Config struct {
	DBUrl         string
	PublicBaseURL string
	AdminEmail    string
	ResendAPIKey  string
	FromEmail     string
	Port          string
}

func Load() *Config {
	fromEmail := os.Getenv("FROM_EMAIL")
	if fromEmail == "" {
		fromEmail = "noreply@vibify.app"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	publicBaseURL := os.Getenv("PUBLIC_BASE_URL")
	if publicBaseURL == "" {
		publicBaseURL = "http://localhost:8080"
	}

	return &Config{
		DBUrl:         os.Getenv("DB_URL"),
		PublicBaseURL: publicBaseURL,
		AdminEmail:    os.Getenv("ADMIN_EMAIL"),
		ResendAPIKey:  os.Getenv("RESEND_API_KEY"),
		FromEmail:     fromEmail,
		Port:          port,
	}
}

// IsHTTPS reports whether the public base URL uses HTTPS.
// Used to set the Secure flag on session cookies.
func (c *Config) IsHTTPS() bool {
	return strings.HasPrefix(c.PublicBaseURL, "https://")
}
