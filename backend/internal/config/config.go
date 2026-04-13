package config

import "os"

type Config struct {
	DBUrl         string
	PublicBaseURL string
	AdminPassword string
	Port          string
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
	}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	if cfg.PublicBaseURL == "" {
		cfg.PublicBaseURL = "http://localhost:8080"
	}
	return cfg
}
