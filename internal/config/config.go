package config

import (
	"errors"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

var (
	// ErrJWTSecretRequired is returned when JWT_SECRET is not set in production
	ErrJWTSecretRequired = errors.New("JWT_SECRET environment variable is required")
	// ErrJWTSecretTooShort is returned when JWT_SECRET is too short
	ErrJWTSecretTooShort = errors.New("JWT_SECRET must be at least 32 characters")
	// ErrDatabaseURLRequired is returned when DATABASE_URL is not set
	ErrDatabaseURLRequired = errors.New("DATABASE_URL environment variable is required")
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

	// TLS configuration
	TLS TLSConfig
}

// TLSConfig holds TLS configuration for HTTPS.
type TLSConfig struct {
	Enabled  bool
	CertFile string
	KeyFile  string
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

	// Validate required settings
	jwtSecret := os.Getenv("JWT_SECRET")
	databaseURL := os.Getenv("DATABASE_URL")

	// In production, require proper JWT_SECRET
	if env == "production" {
		if jwtSecret == "" {
			return nil, ErrJWTSecretRequired
		}
		if len(jwtSecret) < 32 {
			return nil, ErrJWTSecretTooShort
		}
		if databaseURL == "" {
			return nil, ErrDatabaseURLRequired
		}
	} else {
		// In development, use defaults but warn if using insecure defaults
		if jwtSecret == "" {
			jwtSecret = "dev-only-secret-do-not-use-in-prod-" + strings.Repeat("x", 32)
		}
		if databaseURL == "" {
			databaseURL = "postgres://litegate:litegate@localhost:5432/litegate?sslmode=disable"
		}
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
		DatabaseURL: databaseURL,
		JWTSecret:   jwtSecret,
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
		TLS: TLSConfig{
			Enabled:  getEnvBool("TLS_ENABLED", false),
			CertFile: getEnv("TLS_CERT_FILE", ""),
			KeyFile:  getEnv("TLS_KEY_FILE", ""),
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

// ValidateWebhookURL validates a webhook URL for SSRF prevention.
// It ensures the URL uses HTTPS (in production), is not a private/internal IP,
// and doesn't target localhost or metadata endpoints.
func ValidateWebhookURL(urlStr string, isProduction bool) error {
	parsed, err := url.Parse(urlStr)
	if err != nil {
		return errors.New("invalid URL format")
	}

	// Require HTTPS in production
	if isProduction && parsed.Scheme != "https" {
		return errors.New("webhook URL must use HTTPS in production")
	}

	// Only allow http or https
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return errors.New("webhook URL must use HTTP or HTTPS")
	}

	host := parsed.Hostname()

	// Block localhost and loopback (always, even in development)
	if host == "localhost" || host == "127.0.0.1" || host == "::1" {
		return errors.New("webhook URL cannot target localhost")
	}

	// Block cloud metadata endpoints (always, even in development)
	metadataHosts := []string{
		"169.254.169.254", // AWS, GCP, Azure metadata
		"metadata.google.internal",
		"metadata.goog",
	}
	for _, mh := range metadataHosts {
		if host == mh {
			return errors.New("webhook URL cannot target cloud metadata endpoints")
		}
	}

	// In production, also check resolved IPs for private addresses
	// This prevents SSRF attacks via DNS rebinding or internal hostnames
	if isProduction {
		ips, err := net.LookupIP(host)
		if err == nil {
			for _, ip := range ips {
				if isPrivateIP(ip) {
					return errors.New("webhook URL cannot target private/internal IP addresses")
				}
			}
		}
	}

	return nil
}

// isPrivateIP checks if an IP is private, loopback, link-local, or otherwise internal.
func isPrivateIP(ip net.IP) bool {
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return true
	}

	// Check for additional reserved ranges
	// 169.254.0.0/16 (link-local) - already covered by IsLinkLocalUnicast
	// 100.64.0.0/10 (Carrier-grade NAT)
	cgnat := net.IPNet{
		IP:   net.ParseIP("100.64.0.0"),
		Mask: net.CIDRMask(10, 32),
	}
	if cgnat.Contains(ip) {
		return true
	}

	return false
}
