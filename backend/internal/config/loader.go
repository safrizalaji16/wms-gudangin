package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Load reads .env, if there is one, and the environment. Variables that are
// already set win over .env.
func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return Config{}, fmt.Errorf("read .env: %w", err)
	}

	return Config{
		App: App{
			Env:         getEnv("APP_ENV", "development"),
			FrontendURL: getEnv("FRONTEND_URL", "http://localhost:5173"),
		},
		Server: Server{
			Host:                  getEnv("SERVER_HOST", "0.0.0.0"),
			Port:                  getEnv("SERVER_PORT", "3000"),
			ReadTimeoutSeconds:    getEnvInt("SERVER_READ_TIMEOUT_SECONDS", 10),
			WriteTimeoutSeconds:   getEnvInt("SERVER_WRITE_TIMEOUT_SECONDS", 10),
			IdleTimeoutSeconds:    getEnvInt("SERVER_IDLE_TIMEOUT_SECONDS", 60),
			RequestTimeoutSeconds: getEnvInt("SERVER_REQUEST_TIMEOUT_SECONDS", 10),
			BodyLimitBytes:        getEnvInt("SERVER_BODY_LIMIT_BYTES", 1048576),
			TrustedProxies:        getEnvList("TRUSTED_PROXIES"),
		},
		Database: Database{
			Host:            getEnv("DB_HOST", "localhost"),
			Port:            getEnv("DB_PORT", "5432"),
			User:            getEnv("DB_USER", "postgres"),
			Password:        os.Getenv("DB_PASSWORD"),
			Name:            getEnv("DB_NAME", "wms-gudangin"),
			Tz:              getEnv("DB_TZ", "Asia/Jakarta"),
			SSLMode:         getEnv("DB_SSLMODE", "disable"),
			MaxOpenConns:    getEnvInt("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns:    getEnvInt("DB_MAX_IDLE_CONNS", 5),
			ConnMaxLifetime: getEnvInt("DB_CONN_MAX_LIFETIME_SECONDS", 300),
			PingTimeout:     getEnvInt("DB_PING_TIMEOUT_SECONDS", 5),
		},
		JWT: JWT{
			Secret:          os.Getenv("JWT_SECRET"),
			ExpirationHours: getEnvInt("JWT_EXPIRATION_HOURS", 24),
		},
		CORS: CORS{
			AllowOrigins: getEnv("CORS_ALLOW_ORIGINS", "http://localhost:5173"),
			AllowMethods: getEnv("CORS_ALLOW_METHODS", "GET,POST,PUT,DELETE,OPTIONS"),
			AllowHeaders: getEnv("CORS_ALLOW_HEADERS", "Content-Type,Authorization,X-Request-ID"),
		},
		Security: Security{
			EnableSecurityHeaders: getEnvBool("ENABLE_SECURITY_HEADERS", true),
		},
		Pagination: Pagination{
			DefaultLimit: getEnvInt("PAGINATION_DEFAULT_LIMIT", 10),
			MaxLimit:     getEnvInt("PAGINATION_MAX_LIMIT", 100),
		},
	}, nil
}

func getEnv(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func getEnvInt(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func getEnvBool(key string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvList(key string) []string {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		value := strings.TrimSpace(part)
		if value != "" {
			values = append(values, value)
		}
	}
	return values
}
