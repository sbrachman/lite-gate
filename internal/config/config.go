package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        int
	Env         string
	DatabaseURL string
	JWTSecret   string
	FrontendURL string

	LogLevel  string
	LogFormat string

	Google GoogleOAuth
	GitHub GitHubOAuth
}

type GoogleOAuth struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

type GitHubOAuth struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	port, _ := strconv.Atoi(getEnv("PORT", "8080"))

	env := getEnv("ENV", "development")
	logFormat := getEnv("LOG_FORMAT", "text")
	if env == "production" {
		logFormat = getEnv("LOG_FORMAT", "json")
	}

	return &Config{
		Port:        port,
		Env:         env,
		DatabaseURL: getEnv("DATABASE_URL", "postgres://litegate:litegate@localhost:5432/litegate?sslmode=disable"),
		JWTSecret:   getEnv("JWT_SECRET", "default-secret-change-me"),
		FrontendURL: getEnv("FRONTEND_URL", "http://localhost:5173"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),
		LogFormat:   logFormat,

		Google: GoogleOAuth{
			ClientID:     getEnv("GOOGLE_CLIENT_ID", ""),
			ClientSecret: getEnv("GOOGLE_CLIENT_SECRET", ""),
			RedirectURL:  getEnv("GOOGLE_REDIRECT_URL", "http://localhost:8080/auth/google/callback"),
		},
		GitHub: GitHubOAuth{
			ClientID:     getEnv("GITHUB_CLIENT_ID", ""),
			ClientSecret: getEnv("GITHUB_CLIENT_SECRET", ""),
			RedirectURL:  getEnv("GITHUB_REDIRECT_URL", "http://localhost:8080/auth/github/callback"),
		},
	}, nil
}

func (c *Config) IsDevelopment() bool {
	return c.Env == "development"
}

func (c *Config) IsProduction() bool {
	return c.Env == "production"
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
