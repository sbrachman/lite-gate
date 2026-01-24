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
	OIDC   OIDCConfig

	// Cache configuration
	Cache CacheConfig

	// Redis configuration (optional)
	Redis RedisConfig

	// Rate Limit configuration
	RateLimit RateLimitConfig

	// Analytics configuration
	Analytics AnalyticsConfig
}

// AnalyticsConfig holds analytics retention configuration.
type AnalyticsConfig struct {
	RetentionDays int
}

// CacheConfig holds cache configuration.
type CacheConfig struct {
	Enabled     bool
	TTLSeconds  int
	MaxItems    int
	CleanupSecs int
}

// RedisConfig holds Redis configuration.
type RedisConfig struct {
	Enabled  bool
	Addr     string
	Password string
	DB       int
}

type RateLimitConfig struct {
	Enabled           bool
	APIRequestsPerMin int
	SDKRequestsPerMin int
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

type OIDCConfig struct {
	Issuer       string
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

	cacheEnabled := getEnvBool("CACHE_ENABLED", true)
	cacheTTL, _ := strconv.Atoi(getEnv("CACHE_TTL_SECONDS", "300"))
	cacheMaxItems, _ := strconv.Atoi(getEnv("CACHE_MAX_ITEMS", "10000"))
	cacheCleanup, _ := strconv.Atoi(getEnv("CACHE_CLEANUP_SECONDS", "60"))

	redisEnabled := getEnvBool("REDIS_ENABLED", false)
	redisDB, _ := strconv.Atoi(getEnv("REDIS_DB", "0"))

	rateLimitEnabled := getEnvBool("RATE_LIMIT_ENABLED", true)
	apiRateLimit, _ := strconv.Atoi(getEnv("RATE_LIMIT_API_RPM", "1000"))
	sdkRateLimit, _ := strconv.Atoi(getEnv("RATE_LIMIT_SDK_RPM", "1000"))

	analyticsRetention, _ := strconv.Atoi(getEnv("ANALYTICS_RETENTION_DAYS", "30"))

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
		OIDC: OIDCConfig{
			Issuer:       getEnv("OIDC_ISSUER", ""),
			ClientID:     getEnv("OIDC_CLIENT_ID", ""),
			ClientSecret: getEnv("OIDC_CLIENT_SECRET", ""),
			RedirectURL:  getEnv("OIDC_REDIRECT_URL", "http://localhost:8080/auth/oidc/callback"),
		},
		Cache: CacheConfig{
			Enabled:     cacheEnabled,
			TTLSeconds:  cacheTTL,
			MaxItems:    cacheMaxItems,
			CleanupSecs: cacheCleanup,
		},
		Redis: RedisConfig{
			Enabled:  redisEnabled,
			Addr:     getEnv("REDIS_ADDR", "localhost:6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       redisDB,
		},
		RateLimit: RateLimitConfig{
			Enabled:           rateLimitEnabled,
			APIRequestsPerMin: apiRateLimit,
			SDKRequestsPerMin: sdkRateLimit,
		},
		Analytics: AnalyticsConfig{
			RetentionDays: analyticsRetention,
		},
	}, nil
}

func getEnvBool(key string, defaultValue bool) bool {
	val := os.Getenv(key)
	if val == "" {
		return defaultValue
	}
	return val == "true" || val == "1" || val == "yes"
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
