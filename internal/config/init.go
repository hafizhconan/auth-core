package config

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/visea-hive/auth-core/pkg/crypto"
	jwtpkg "github.com/visea-hive/auth-core/pkg/jwt"
	"github.com/visea-hive/auth-core/pkg/logger"
	"github.com/visea-hive/auth-core/pkg/notifier"
)

// InitLogger configures the global slog logger based on environment.
func InitLogger(env string) {
	var handler slog.Handler

	if env == "production" {
		// JSON format for production (easy to parse by log aggregators)
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
	} else {
		// Human-readable text format for development
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		})
	}

	slog.SetDefault(slog.New(handler))
}

// InitTimezone sets the local timezone for the application.
func InitTimezone(timezone string) {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		slog.Error("Failed to load timezone, using UTC", "timezone", timezone, "error", err)
		return
	}

	time.Local = loc
	slog.Info("Timezone configured", "timezone", timezone)
}

// InitCORS configures CORS middleware on the given Gin engine.
func InitCORS(router *gin.Engine, cfg *CORSConfig) {
	allowedOrigins := strings.Split(cfg.AllowedOrigins, ",")

	corsConfig := cors.Config{
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "Accept-Language"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}

	if cfg.AllowedOrigins == "*" || cfg.AllowedOrigins == "all" {
		corsConfig.AllowOriginFunc = func(origin string) bool { return true }
	} else {
		corsConfig.AllowOrigins = allowedOrigins
	}

	router.Use(cors.New(corsConfig))
}

// InitNotifier creates the appropriate notifier from config, wires it into
// the unified logger (slog + notification in one call), and returns the logger.
func InitNotifier(cfg *NotificationConfig) *logger.Logger {
	var n notifier.Notifier

	if cfg.Enabled && cfg.WebhookURL != "" {
		n = notifier.NewWebhookNotifier(cfg.WebhookURL, cfg.Provider)
		slog.Info("Notification enabled", "provider", cfg.Provider)
	} else {
		n = notifier.NewNoOpNotifier()
		slog.Info("Notification disabled (using noop)")
	}

	log := logger.New(notifier.NewAsync(n))
	logger.SetDefault(log)
	return log
}

// InitHasher creates a Hasher using the secret pepper from config.
// Logs a warning if HASH_SECRET is empty (only acceptable in local dev).
func InitHasher(cfg *HashConfig) *crypto.Hasher {
	if cfg.Secret == "" {
		slog.Warn("HASH_SECRET is not set — password hashing has no pepper (unsafe in production)")
	}
	return crypto.New(cfg.Secret)
}

// parseRSAPrivateKeyFromBase64 decodes a base64-encoded RSA private key PEM string.
// Supports both PKCS#1 (-----BEGIN RSA PRIVATE KEY-----) and PKCS#8 (-----BEGIN PRIVATE KEY-----) formats.
func parseRSAPrivateKeyFromBase64(b64 string) (*rsa.PrivateKey, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64))
	if err != nil {
		return nil, fmt.Errorf("jwt: failed to base64-decode private key: %w", err)
	}
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, fmt.Errorf("jwt: failed to decode PEM block from private key")
	}

	var key *rsa.PrivateKey
	switch block.Type {
	case "RSA PRIVATE KEY":
		// PKCS#1 format (openssl genrsa output)
		key, err = x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("jwt: failed to parse PKCS#1 RSA private key: %w", err)
		}
	case "PRIVATE KEY":
		// PKCS#8 format
		parsed, parseErr := x509.ParsePKCS8PrivateKey(block.Bytes)
		if parseErr != nil {
			return nil, fmt.Errorf("jwt: failed to parse PKCS#8 private key: %w", parseErr)
		}
		var ok bool
		key, ok = parsed.(*rsa.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("jwt: PKCS#8 key is not an RSA private key")
		}
	default:
		return nil, fmt.Errorf("jwt: unsupported PEM block type: %s", block.Type)
	}

	// Recompute CRT values to ensure Go's stricter RSA validation passes
	key.Precompute()
	return key, nil
}

// InitJWT creates a JWT Manager using the RSA private key and TTL from config.
// Logs a warning if JWT_PRIVATE_KEY is empty (unsafe in production).
func InitJWT(cfg *JWTConfig) *jwtpkg.Manager {
	if cfg.PrivateKey == "" {
		slog.Warn("JWT_PRIVATE_KEY is not set — JWT signing will fail (unsafe in production)")
	}
	ttl := time.Duration(cfg.AccessTTLMins) * time.Minute
	privKey, err := parseRSAPrivateKeyFromBase64(cfg.PrivateKey)
	if err != nil {
		slog.Error("Failed to load JWT private key", "error", err)
		os.Exit(1)
	}
	return jwtpkg.New(privKey, ttl)
}

// InitRedis creates and validates a Redis client connection.
func InitRedis(cfg *RedisConfig) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       0, // use default DB
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis connection failed: %w", err)
	}

	return rdb, nil
}
