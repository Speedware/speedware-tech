package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Host          string
	Port          string
	DatabaseURL   string
	DataDir       string
	WebDir        string
	SiteURL       string
	MaxUploadMB   int64
	TrustProxy    int
	AdminLogin    string
	AdminPassword string
	TranslateURL  string
}

func Load() Config {
	return Config{
		Host:          os.Getenv("HOST"),
		Port:          env("PORT", "3000"),
		DatabaseURL:   env("DATABASE_URL", "postgresql://speedware:speedware@localhost:5432/speedware"),
		DataDir:       env("DATA_DIR", "data"),
		WebDir:        env("WEB_DIR", "web/dist"),
		SiteURL:       strings.TrimRight(env("SITE_URL", "https://speedware.tech"), "/"),
		MaxUploadMB:   int64(envInt("MAX_UPLOAD_MB", 2048)),
		TrustProxy:    envInt("TRUST_PROXY", 1),
		AdminLogin:    os.Getenv("ADMIN_LOGIN"),
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
		TranslateURL:  strings.TrimRight(os.Getenv("TRANSLATE_URL"), "/"),
	}
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func envInt(name string, fallback int) int {
	value, err := strconv.Atoi(os.Getenv(name))
	if err != nil || value < 0 {
		return fallback
	}
	return value
}
