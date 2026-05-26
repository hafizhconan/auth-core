package config

import (
	"fmt"
	"os"
)

// Config holds all application configuration.
type Config struct {
	App          AppConfig
	DB           DBConfig
	CORS         CORSConfig
	Notification NotificationConfig
	Hash         HashConfig
	JWT          JWTConfig
	Redis        RedisConfig
}

// RedisConfig holds Redis cache connection settings.
type RedisConfig struct {
	Host     string
	Port     string
	Password string
}

// NotificationConfig holds notification provider settings.
type NotificationConfig struct {
	Enabled    bool
	Provider   string // "slack", "mattermost", etc.
	WebhookURL string
}

// HashConfig holds password hashing settings.
type HashConfig struct {
	Secret string // HASH_SECRET env var — used as argon2id pepper
}

// JWTConfig holds JWT signing settings.
type JWTConfig struct {
	PrivateKey    string // JWT_PRIVATE_KEY env var — base64-encoded RSA private key PEM
	AccessTTLMins int    // JWT_ACCESS_TTL_MINUTES (default: 15)
}

// CORSConfig holds CORS settings.
type CORSConfig struct {
	AllowedOrigins string
}

// AppConfig holds application-level settings.
type AppConfig struct {
	Name        string
	Env         string
	URL         string
	Port        string
	Timezone    string
	InternalKey string // INTERNAL_SERVICE_KEY — used to authenticate internal cron endpoints
}

// DBConfig holds database connection settings.
type DBConfig struct {
	Host     string
	User     string
	Password string
	Name     string
	Port        string
	SSLMode     string
	Timezone    string
	AutoMigrate bool
}

// Load reads environment variables and returns a Config instance.
func Load() *Config {
	appEnv := getEnv("APP_ENV", "local")
	return &Config{
		App: AppConfig{
			Name:        getEnv("APP_NAME", "App"),
			Env:         appEnv,
			URL:         getEnv("APP_URL", "http://localhost:8080"),
			Port:        getEnv("APP_PORT", "8080"),
			Timezone:    getEnv("APP_TIMEZONE", "Asia/Jakarta"),
			InternalKey: getEnv("INTERNAL_SERVICE_KEY", ""),
		},
		DB: DBConfig{
			Host:        getEnv("DB_HOST", "localhost"),
			User:        getEnv("DB_USER", "postgres"),
			Password:    getEnv("DB_PASSWORD", ""),
			Name:        getEnv("DB_NAME", "sister"),
			Port:        getEnv("DB_PORT", "5432"),
			SSLMode:     getEnv("DB_SSLMODE", "disable"),
			Timezone:    getEnv("DB_TIMEZONE", "Asia/Jakarta"),
			AutoMigrate: getEnvBool("DB_AUTO_MIGRATE", appEnv != "local"),
		},
		CORS: CORSConfig{
			AllowedOrigins: getEnv("ALLOWED_ORIGINS", "http://localhost:3000"),
		},
		Notification: NotificationConfig{
			Enabled:    getEnvBool("NOTIFICATION_ENABLED", false),
			Provider:   getEnv("NOTIFICATION_PROVIDER", "slack"),
			WebhookURL: getEnv("NOTIFICATION_WEBHOOK_URL", ""),
		},
		Hash: HashConfig{
			Secret: getEnv("HASH_SECRET", ""),
		},
		JWT: JWTConfig{
			PrivateKey:    getEnv("JWT_PRIVATE_KEY", ""),
			AccessTTLMins: getEnvInt("JWT_ACCESS_TTL_MINUTES", 15),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnv("REDIS_PORT", "6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
		},
	}
}

// DSN returns the PostgreSQL connection string.
func (db *DBConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s search_path=public",
		db.Host, db.User, db.Password, db.Name, db.Port, db.SSLMode, db.Timezone,
	)
}

// getEnv reads an environment variable or returns a default value.
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

// getEnvInt reads an integer environment variable or returns a default value.
func getEnvInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		var n int
		if _, err := fmt.Sscanf(value, "%d", &n); err == nil {
			return n
		}
	}
	return defaultValue
}

// getEnvBool reads a boolean environment variable or returns a default value.
func getEnvBool(key string, defaultValue bool) bool {
	if value, exists := os.LookupEnv(key); exists {
		return value == "true" || value == "1"
	}
	return defaultValue
}

