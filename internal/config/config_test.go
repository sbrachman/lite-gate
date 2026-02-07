package config

import (
	"strings"
	"testing"
)

func TestLoad_Defaults(t *testing.T) {
	// Clear any environment variables that might affect the test
	t.Setenv("PORT", "")
	t.Setenv("ENV", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("JWT_SECRET", "")
	t.Setenv("FRONTEND_URL", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("LOG_FORMAT", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	// Verify default values
	if cfg.Port != 8080 {
		t.Errorf("Port = %d, want 8080", cfg.Port)
	}

	if cfg.Env != "development" {
		t.Errorf("Env = %q, want %q", cfg.Env, "development")
	}

	expectedDB := "postgres://litegate:litegate@localhost:5432/litegate?sslmode=disable"
	if cfg.DatabaseURL != expectedDB {
		t.Errorf("DatabaseURL = %q, want %q", cfg.DatabaseURL, expectedDB)
	}

	expectedJWT := "dev-only-secret-do-not-use-in-prod-" + strings.Repeat("x", 32)
	if cfg.JWTSecret != expectedJWT {
		t.Errorf("JWTSecret length = %d, want %d", len(cfg.JWTSecret), len(expectedJWT))
	}

	if cfg.FrontendURL != "http://localhost:5173" {
		t.Errorf("FrontendURL = %q, want %q", cfg.FrontendURL, "http://localhost:5173")
	}

	if cfg.LogLevel != "info" {
		t.Errorf("LogLevel = %q, want %q", cfg.LogLevel, "info")
	}

	if cfg.LogFormat != "text" {
		t.Errorf("LogFormat = %q, want %q", cfg.LogFormat, "text")
	}

	// Verify cache defaults
	if !cfg.Cache.Enabled {
		t.Error("Cache.Enabled = false, want true")
	}

	if cfg.Cache.TTLSeconds != 300 {
		t.Errorf("Cache.TTLSeconds = %d, want 300", cfg.Cache.TTLSeconds)
	}

	if cfg.Cache.MaxItems != 10000 {
		t.Errorf("Cache.MaxItems = %d, want 10000", cfg.Cache.MaxItems)
	}

	if cfg.Cache.CleanupSecs != 60 {
		t.Errorf("Cache.CleanupSecs = %d, want 60", cfg.Cache.CleanupSecs)
	}

	// Verify Redis defaults
	if cfg.Redis.Enabled {
		t.Error("Redis.Enabled = true, want false")
	}

	if cfg.Redis.Addr != "localhost:6379" {
		t.Errorf("Redis.Addr = %q, want %q", cfg.Redis.Addr, "localhost:6379")
	}

	if cfg.Redis.DB != 0 {
		t.Errorf("Redis.DB = %d, want 0", cfg.Redis.DB)
	}

	// Verify RateLimit defaults
	if !cfg.RateLimit.Enabled {
		t.Error("RateLimit.Enabled = false, want true")
	}

	if cfg.RateLimit.APIRequestsPerMin != 1000 {
		t.Errorf("RateLimit.APIRequestsPerMin = %d, want 1000", cfg.RateLimit.APIRequestsPerMin)
	}

	if cfg.RateLimit.SDKRequestsPerMin != 1000 {
		t.Errorf("RateLimit.SDKRequestsPerMin = %d, want 1000", cfg.RateLimit.SDKRequestsPerMin)
	}

	// Verify Analytics defaults
	if cfg.Analytics.RetentionDays != 30 {
		t.Errorf("Analytics.RetentionDays = %d, want 30", cfg.Analytics.RetentionDays)
	}

	// Verify TLS defaults
	if cfg.TLS.Enabled {
		t.Error("TLS.Enabled = true, want false")
	}
}

func TestLoad_CustomValues(t *testing.T) {
	t.Setenv("PORT", "9000")
	t.Setenv("ENV", "staging")
	t.Setenv("DATABASE_URL", "postgres://custom:custom@db:5432/custom")
	t.Setenv("JWT_SECRET", "custom-secret-that-is-at-least-32-chars-long")
	t.Setenv("FRONTEND_URL", "https://example.com")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("LOG_FORMAT", "json")
	t.Setenv("CACHE_TTL_SECONDS", "600")
	t.Setenv("CACHE_MAX_ITEMS", "5000")
	t.Setenv("REDIS_ENABLED", "true")
	t.Setenv("REDIS_ADDR", "redis:6379")
	t.Setenv("REDIS_PASSWORD", "secret")
	t.Setenv("REDIS_DB", "1")
	t.Setenv("RATE_LIMIT_API_RPM", "2000")
	t.Setenv("RATE_LIMIT_SDK_RPM", "3000")
	t.Setenv("ANALYTICS_RETENTION_DAYS", "90")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if cfg.Port != 9000 {
		t.Errorf("Port = %d, want 9000", cfg.Port)
	}

	if cfg.Env != "staging" {
		t.Errorf("Env = %q, want %q", cfg.Env, "staging")
	}

	if cfg.DatabaseURL != "postgres://custom:custom@db:5432/custom" {
		t.Errorf("DatabaseURL = %q, want %q", cfg.DatabaseURL, "postgres://custom:custom@db:5432/custom")
	}

	if cfg.JWTSecret != "custom-secret-that-is-at-least-32-chars-long" {
		t.Errorf("JWTSecret = %q, want %q", cfg.JWTSecret, "custom-secret-that-is-at-least-32-chars-long")
	}

	if cfg.FrontendURL != "https://example.com" {
		t.Errorf("FrontendURL = %q, want %q", cfg.FrontendURL, "https://example.com")
	}

	if cfg.LogLevel != "debug" {
		t.Errorf("LogLevel = %q, want %q", cfg.LogLevel, "debug")
	}

	if cfg.LogFormat != "json" {
		t.Errorf("LogFormat = %q, want %q", cfg.LogFormat, "json")
	}

	if cfg.Cache.TTLSeconds != 600 {
		t.Errorf("Cache.TTLSeconds = %d, want 600", cfg.Cache.TTLSeconds)
	}

	if cfg.Cache.MaxItems != 5000 {
		t.Errorf("Cache.MaxItems = %d, want 5000", cfg.Cache.MaxItems)
	}

	if !cfg.Redis.Enabled {
		t.Error("Redis.Enabled = false, want true")
	}

	if cfg.Redis.Addr != "redis:6379" {
		t.Errorf("Redis.Addr = %q, want %q", cfg.Redis.Addr, "redis:6379")
	}

	if cfg.Redis.Password != "secret" {
		t.Errorf("Redis.Password = %q, want %q", cfg.Redis.Password, "secret")
	}

	if cfg.Redis.DB != 1 {
		t.Errorf("Redis.DB = %d, want 1", cfg.Redis.DB)
	}

	if cfg.RateLimit.APIRequestsPerMin != 2000 {
		t.Errorf("RateLimit.APIRequestsPerMin = %d, want 2000", cfg.RateLimit.APIRequestsPerMin)
	}

	if cfg.RateLimit.SDKRequestsPerMin != 3000 {
		t.Errorf("RateLimit.SDKRequestsPerMin = %d, want 3000", cfg.RateLimit.SDKRequestsPerMin)
	}

	if cfg.Analytics.RetentionDays != 90 {
		t.Errorf("Analytics.RetentionDays = %d, want 90", cfg.Analytics.RetentionDays)
	}
}

func TestLoad_ProductionDefaults(t *testing.T) {
	t.Setenv("ENV", "production")
	t.Setenv("DATABASE_URL", "postgres://prod:prod@db:5432/prod")
	t.Setenv("JWT_SECRET", "production-secret-that-is-long-enough-for-security")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	// In production, log format should default to JSON
	if cfg.LogFormat != "json" {
		t.Errorf("LogFormat = %q, want %q in production", cfg.LogFormat, "json")
	}

	if !cfg.IsProduction() {
		t.Error("IsProduction() = false, want true")
	}

	if cfg.IsDevelopment() {
		t.Error("IsDevelopment() = true, want false")
	}
}

func TestLoad_ProductionValidation_MissingJWTSecret(t *testing.T) {
	t.Setenv("ENV", "production")
	t.Setenv("DATABASE_URL", "postgres://prod:prod@db:5432/prod")
	t.Setenv("JWT_SECRET", "")

	_, err := Load()
	if err != ErrJWTSecretRequired {
		t.Errorf("Load() error = %v, want %v", err, ErrJWTSecretRequired)
	}
}

func TestLoad_ProductionValidation_JWTSecretTooShort(t *testing.T) {
	t.Setenv("ENV", "production")
	t.Setenv("DATABASE_URL", "postgres://prod:prod@db:5432/prod")
	t.Setenv("JWT_SECRET", "short")

	_, err := Load()
	if err != ErrJWTSecretTooShort {
		t.Errorf("Load() error = %v, want %v", err, ErrJWTSecretTooShort)
	}
}

func TestLoad_ProductionValidation_JWTSecretExactly32Chars(t *testing.T) {
	t.Setenv("ENV", "production")
	t.Setenv("DATABASE_URL", "postgres://prod:prod@db:5432/prod")
	t.Setenv("JWT_SECRET", "12345678901234567890123456789012") // exactly 32 chars

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed with 32 char JWT secret: %v", err)
	}

	if cfg.JWTSecret != "12345678901234567890123456789012" {
		t.Errorf("JWTSecret not set correctly")
	}
}

func TestLoad_ProductionValidation_MissingDatabaseURL(t *testing.T) {
	t.Setenv("ENV", "production")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("JWT_SECRET", "production-secret-that-is-long-enough-for-security")

	_, err := Load()
	if err != ErrDatabaseURLRequired {
		t.Errorf("Load() error = %v, want %v", err, ErrDatabaseURLRequired)
	}
}

func TestValidateWebhookURL_ValidHTTPS(t *testing.T) {
	tests := []struct {
		name         string
		url          string
		isProduction bool
	}{
		{
			name:         "HTTPS in production",
			url:          "https://example.com/webhook",
			isProduction: true,
		},
		{
			name:         "HTTPS in development",
			url:          "https://example.com/webhook",
			isProduction: false,
		},
		{
			name:         "HTTPS with path",
			url:          "https://api.example.com/v1/webhooks/receive",
			isProduction: true,
		},
		{
			name:         "HTTPS with port",
			url:          "https://example.com:8443/webhook",
			isProduction: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateWebhookURL(tt.url, tt.isProduction)
			if err != nil {
				t.Errorf("ValidateWebhookURL(%q, %v) = %v, want nil", tt.url, tt.isProduction, err)
			}
		})
	}
}

func TestValidateWebhookURL_HTTPInDevelopment(t *testing.T) {
	// HTTP is allowed in development
	err := ValidateWebhookURL("http://example.com/webhook", false)
	if err != nil {
		t.Errorf("ValidateWebhookURL(HTTP, development) = %v, want nil", err)
	}
}

func TestValidateWebhookURL_HTTPInProduction(t *testing.T) {
	// HTTP is not allowed in production
	err := ValidateWebhookURL("http://example.com/webhook", true)
	if err == nil {
		t.Error("ValidateWebhookURL(HTTP, production) = nil, want error")
	}
	if !strings.Contains(err.Error(), "HTTPS") {
		t.Errorf("ValidateWebhookURL(HTTP, production) error = %v, want HTTPS error", err)
	}
}

func TestValidateWebhookURL_InvalidSchemes(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{name: "FTP scheme", url: "ftp://example.com/webhook"},
		{name: "File scheme", url: "file:///etc/passwd"},
		{name: "JavaScript scheme", url: "javascript:alert(1)"},
		{name: "Data scheme", url: "data:text/html,<script>alert(1)</script>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateWebhookURL(tt.url, false)
			if err == nil {
				t.Errorf("ValidateWebhookURL(%q) = nil, want error", tt.url)
			}
		})
	}
}

func TestValidateWebhookURL_InvalidFormat(t *testing.T) {
	tests := []string{
		"not-a-url",
		"://missing-scheme",
		"",
	}

	for _, url := range tests {
		t.Run(url, func(t *testing.T) {
			err := ValidateWebhookURL(url, false)
			if err == nil {
				t.Errorf("ValidateWebhookURL(%q) = nil, want error", url)
			}
		})
	}
}

func TestValidateWebhookURL_BlocksLocalhost(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{name: "localhost", url: "https://localhost/webhook"},
		{name: "localhost with port", url: "https://localhost:8080/webhook"},
		{name: "127.0.0.1", url: "https://127.0.0.1/webhook"},
		{name: "127.0.0.1 with port", url: "https://127.0.0.1:8080/webhook"},
		{name: "IPv6 loopback", url: "https://[::1]/webhook"},
		{name: "IPv6 loopback with port", url: "https://[::1]:8080/webhook"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test both development and production
			for _, isProd := range []bool{false, true} {
				err := ValidateWebhookURL(tt.url, isProd)
				if err == nil {
					t.Errorf("ValidateWebhookURL(%q, %v) = nil, want error", tt.url, isProd)
				}
				if !strings.Contains(err.Error(), "localhost") {
					t.Errorf("ValidateWebhookURL(%q, %v) error = %v, want localhost error", tt.url, isProd, err)
				}
			}
		})
	}
}

func TestValidateWebhookURL_BlocksMetadataEndpoints(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{name: "AWS/GCP/Azure metadata IP", url: "https://169.254.169.254/latest/meta-data/"},
		{name: "GCP metadata hostname", url: "https://metadata.google.internal/computeMetadata/v1/"},
		{name: "GCP metadata short", url: "https://metadata.goog/computeMetadata/v1/"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test both development and production
			for _, isProd := range []bool{false, true} {
				err := ValidateWebhookURL(tt.url, isProd)
				if err == nil {
					t.Errorf("ValidateWebhookURL(%q, %v) = nil, want error", tt.url, isProd)
				}
				if !strings.Contains(err.Error(), "metadata") {
					t.Errorf("ValidateWebhookURL(%q, %v) error = %v, want metadata error", tt.url, isProd, err)
				}
			}
		})
	}
}

func TestValidateWebhookURL_ProductionPrivateIPChecks(t *testing.T) {
	// Note: This test validates the DNS resolution logic in production mode.
	// We can't reliably test actual private IP blocking via DNS without
	// controlling DNS responses, but we can verify the function handles
	// DNS lookup failures gracefully and doesn't error on valid public domains.

	// Test that valid public domains pass in production
	// (assuming DNS resolution works in the test environment)
	validPublicURLs := []string{
		"https://example.com/webhook",
		"https://httpbin.org/post",
	}

	for _, url := range validPublicURLs {
		t.Run(url, func(t *testing.T) {
			err := ValidateWebhookURL(url, true)
			// In production, this should succeed if DNS resolves to public IPs
			// or if DNS lookup fails (we don't block on DNS errors)
			if err != nil && strings.Contains(err.Error(), "private/internal") {
				t.Errorf("ValidateWebhookURL(%q, true) = %v, should not block public domains", url, err)
			}
		})
	}
}

func TestGetEnvBool(t *testing.T) {
	tests := []struct {
		name         string
		value        string
		defaultValue bool
		want         bool
	}{
		{name: "empty string uses default true", value: "", defaultValue: true, want: true},
		{name: "empty string uses default false", value: "", defaultValue: false, want: false},
		{name: "true string", value: "true", defaultValue: false, want: true},
		{name: "1 string", value: "1", defaultValue: false, want: true},
		{name: "yes string", value: "yes", defaultValue: false, want: true},
		{name: "false string", value: "false", defaultValue: true, want: false},
		{name: "0 string", value: "0", defaultValue: true, want: false},
		{name: "no string", value: "no", defaultValue: true, want: false},
		{name: "random string", value: "random", defaultValue: true, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key := "TEST_BOOL_VAR"
			if tt.value != "" {
				t.Setenv(key, tt.value)
			} else {
				t.Setenv(key, "")
			}

			got := getEnvBool(key, tt.defaultValue)
			if got != tt.want {
				t.Errorf("getEnvBool(%q=%q, %v) = %v, want %v", key, tt.value, tt.defaultValue, got, tt.want)
			}
		})
	}
}

func TestConfig_IsDevelopment(t *testing.T) {
	tests := []struct {
		env  string
		want bool
	}{
		{env: "development", want: true},
		{env: "production", want: false},
		{env: "staging", want: false},
		{env: "", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.env, func(t *testing.T) {
			cfg := &Config{Env: tt.env}
			got := cfg.IsDevelopment()
			if got != tt.want {
				t.Errorf("Config{Env: %q}.IsDevelopment() = %v, want %v", tt.env, got, tt.want)
			}
		})
	}
}

func TestConfig_IsProduction(t *testing.T) {
	tests := []struct {
		env  string
		want bool
	}{
		{env: "production", want: true},
		{env: "development", want: false},
		{env: "staging", want: false},
		{env: "", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.env, func(t *testing.T) {
			cfg := &Config{Env: tt.env}
			got := cfg.IsProduction()
			if got != tt.want {
				t.Errorf("Config{Env: %q}.IsProduction() = %v, want %v", tt.env, got, tt.want)
			}
		})
	}
}

func TestLoad_OAuthConfig(t *testing.T) {
	t.Setenv("GOOGLE_CLIENT_ID", "google-client-id")
	t.Setenv("GOOGLE_CLIENT_SECRET", "google-secret")
	t.Setenv("GOOGLE_REDIRECT_URL", "https://example.com/auth/google/callback")
	t.Setenv("GITHUB_CLIENT_ID", "github-client-id")
	t.Setenv("GITHUB_CLIENT_SECRET", "github-secret")
	t.Setenv("GITHUB_REDIRECT_URL", "https://example.com/auth/github/callback")
	t.Setenv("OIDC_ISSUER", "https://accounts.example.com")
	t.Setenv("OIDC_CLIENT_ID", "oidc-client-id")
	t.Setenv("OIDC_CLIENT_SECRET", "oidc-secret")
	t.Setenv("OIDC_REDIRECT_URL", "https://example.com/auth/oidc/callback")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	// Verify Google OAuth
	if cfg.Google.ClientID != "google-client-id" {
		t.Errorf("Google.ClientID = %q, want %q", cfg.Google.ClientID, "google-client-id")
	}
	if cfg.Google.ClientSecret != "google-secret" {
		t.Errorf("Google.ClientSecret = %q, want %q", cfg.Google.ClientSecret, "google-secret")
	}
	if cfg.Google.RedirectURL != "https://example.com/auth/google/callback" {
		t.Errorf("Google.RedirectURL = %q, want %q", cfg.Google.RedirectURL, "https://example.com/auth/google/callback")
	}

	// Verify GitHub OAuth
	if cfg.GitHub.ClientID != "github-client-id" {
		t.Errorf("GitHub.ClientID = %q, want %q", cfg.GitHub.ClientID, "github-client-id")
	}
	if cfg.GitHub.ClientSecret != "github-secret" {
		t.Errorf("GitHub.ClientSecret = %q, want %q", cfg.GitHub.ClientSecret, "github-secret")
	}
	if cfg.GitHub.RedirectURL != "https://example.com/auth/github/callback" {
		t.Errorf("GitHub.RedirectURL = %q, want %q", cfg.GitHub.RedirectURL, "https://example.com/auth/github/callback")
	}

	// Verify OIDC
	if cfg.OIDC.Issuer != "https://accounts.example.com" {
		t.Errorf("OIDC.Issuer = %q, want %q", cfg.OIDC.Issuer, "https://accounts.example.com")
	}
	if cfg.OIDC.ClientID != "oidc-client-id" {
		t.Errorf("OIDC.ClientID = %q, want %q", cfg.OIDC.ClientID, "oidc-client-id")
	}
	if cfg.OIDC.ClientSecret != "oidc-secret" {
		t.Errorf("OIDC.ClientSecret = %q, want %q", cfg.OIDC.ClientSecret, "oidc-secret")
	}
	if cfg.OIDC.RedirectURL != "https://example.com/auth/oidc/callback" {
		t.Errorf("OIDC.RedirectURL = %q, want %q", cfg.OIDC.RedirectURL, "https://example.com/auth/oidc/callback")
	}
}

func TestLoad_TLSConfig(t *testing.T) {
	t.Setenv("TLS_ENABLED", "true")
	t.Setenv("TLS_CERT_FILE", "/path/to/cert.pem")
	t.Setenv("TLS_KEY_FILE", "/path/to/key.pem")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if !cfg.TLS.Enabled {
		t.Error("TLS.Enabled = false, want true")
	}

	if cfg.TLS.CertFile != "/path/to/cert.pem" {
		t.Errorf("TLS.CertFile = %q, want %q", cfg.TLS.CertFile, "/path/to/cert.pem")
	}

	if cfg.TLS.KeyFile != "/path/to/key.pem" {
		t.Errorf("TLS.KeyFile = %q, want %q", cfg.TLS.KeyFile, "/path/to/key.pem")
	}
}
