package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all application configuration.
type Config struct {
	App       AppConfig
	Database  DatabaseConfig
	Redis     RedisConfig
	JWT       JWTConfig
	Stripe    StripeConfig
	Resend    ResendConfig
	GCP       GCPConfig
	Supabase  SupabaseConfig
}

// AppConfig holds application-level settings.
type AppConfig struct {
	Port   string
	Env    string // development | staging | production
	Secret string
}

// DatabaseConfig holds PostgreSQL connection settings.
type DatabaseConfig struct {
	URL            string // Supabase PostgreSQL connection URL (overrides individual fields)
	Host           string
	Port           string
	User           string
	Password       string
	Name           string
	MaxOpenConns   int
	MaxIdleConns   int
	ConnMaxLifetime time.Duration
	SSLMode        string
}

// RedisConfig holds Redis connection settings.
type RedisConfig struct {
	URL      string // redis://host:port or host:port format
	Host     string
	Port     string
	Password string
	DB       int
}

// JWTConfig holds JWT authentication settings.
type JWTConfig struct {
	Secret          string
	AccessTokenTTL  int    // minutes (15 as per spec NFR-5)
	RefreshTokenTTL int    // days (7 as per spec NFR-5)
	Issuer          string
}

// StripeConfig holds Stripe payment integration settings.
type StripeConfig struct {
	SecretKey     string
	WebhookSecret string
}

// ResendConfig holds Resend email integration settings.
type ResendConfig struct {
	APIKey string
	Domain string // verified sending domain
}

// GCPConfig holds Google Cloud Platform settings.
type GCPConfig struct {
	ProjectID  string
	Region     string
	SecretMgr  SecretManagerConfig
}

// SecretManagerConfig holds GCP Secret Manager settings (stub for now).
type SecretManagerConfig struct {
	Enabled bool
}

// SupabaseConfig holds Supabase-specific settings.
type SupabaseConfig struct {
	DBURL        string
	AnonKey      string
	ServiceKey   string
	ProjectRef   string
}

// Load reads all configuration from environment variables.
// Defaults are applied where appropriate; values are not validated here
// — call cfg.Validate() after loading to enforce runtime requirements.
func Load() *Config {
	return &Config{
		App: AppConfig{
			Port:   getEnv("APP_PORT", "8080"),
			Env:    getEnv("APP_ENV", "development"),
			Secret: getEnv("APP_SECRET", ""),
		},
		Database: DatabaseConfig{
			URL:      getEnv("SUPABASE_DB_URL", ""),
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "postgres"),
			Name:     getEnv("DB_NAME", "stockwise"),
			SSLMode:  getEnv("DB_SSLMODE", "require"),
			MaxOpenConns:   intEnv("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns:   intEnv("DB_MAX_IDLE_CONNS", 5),
			ConnMaxLifetime: durationEnv("DB_CONN_MAX_LIFETIME", 30*time.Minute),
		},
		Redis: RedisConfig{
			URL:      getEnv("REDIS_URL", ""),
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnv("REDIS_PORT", "6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       intEnv("REDIS_DB", 0),
		},
		JWT: JWTConfig{
			Secret:          getEnv("JWT_SECRET", ""),
			AccessTokenTTL:  intEnv("JWT_ACCESS_TOKEN_TTL", 15),
			RefreshTokenTTL: intEnv("JWT_REFRESH_TOKEN_TTL", 7),
			Issuer:          getEnv("JWT_ISSUER", "stockwise-api"),
		},
		Stripe: StripeConfig{
			SecretKey:     getEnv("STRIPE_SECRET_KEY", ""),
			WebhookSecret: getEnv("STRIPE_WEBHOOK_SECRET", ""),
		},
		Resend: ResendConfig{
			APIKey: getEnv("RESEND_API_KEY", ""),
			Domain: getEnv("RESEND_DOMAIN", ""),
		},
		GCP: GCPConfig{
			ProjectID: getEnv("GCP_PROJECT_ID", ""),
			Region:    getEnv("GCP_REGION", "us-central1"),
			SecretMgr: SecretManagerConfig{
				Enabled: boolEnv("GCP_SECRET_MGR_ENABLED", false),
			},
		},
		Supabase: SupabaseConfig{
			DBURL:      getEnv("SUPABASE_DB_URL", ""),
			AnonKey:    getEnv("SUPABASE_ANON_KEY", ""),
			ServiceKey: getEnv("SUPABASE_SERVICE_KEY", ""),
			ProjectRef: getEnv("SUPABASE_PROJECT_REF", ""),
		},
	}
}

// Validate checks that required configuration values are present.
// Returns the first error found, or nil if the config is valid.
func (c *Config) Validate() error {
	if c.App.Env == "production" {
		if c.JWT.Secret == "" {
			return missingError("JWT_SECRET")
		}
		if c.Database.URL == "" && c.Database.Password == "" {
			return missingError("DB_PASSWORD or SUPABASE_DB_URL")
		}
	}
	return nil
}

func missingError(name string) error {
	return &ConfigError{Field: name, Message: "required environment variable is missing"}
}

// ConfigError represents a configuration validation error.
type ConfigError struct {
	Field   string
	Message string
}

func (e *ConfigError) Error() string {
	return "config: " + e.Message + " (" + e.Field + ")"
}

// --- Helpers ---

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}

func intEnv(key string, defaultValue int) int {
	if s := os.Getenv(key); s != "" {
		if v, err := strconv.Atoi(s); err == nil {
			return v
		}
	}
	return defaultValue
}

func boolEnv(key string, defaultValue bool) bool {
	if s := os.Getenv(key); s != "" {
		return s == "true" || s == "1" || s == "yes"
	}
	return defaultValue
}

func durationEnv(key string, defaultValue time.Duration) time.Duration {
	if s := os.Getenv(key); s != "" {
		if d, err := time.ParseDuration(s); err == nil {
			return d
		}
	}
	return defaultValue
}