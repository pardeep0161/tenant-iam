package config

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds all runtime settings for the HTTP server, database pool, JWTs, and RBAC cache.
type Config struct {
	Port            string
	DatabaseURL     string
	JWTSecret       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	PermCacheTTL    time.Duration
	DBMaxOpenConns  int
	DBMaxIdleConns  int
}

// Load populates Config from .env (if present) and OS environment variables with safe dev defaults.
func Load() Config {
	loadDotEnv(".env")

	return Config{
		Port:            getEnv("PORT", "8080"),
		DatabaseURL:     getEnv("DATABASE_URL", "postgres://iam_user:iam_password@localhost:5432/tenant_iam?sslmode=disable"),
		JWTSecret:       getEnv("JWT_SECRET", "super-secret-dev-key-change-in-prod"),
		AccessTokenTTL:  time.Duration(getEnvInt("ACCESS_TOKEN_TTL_MIN", 15)) * time.Minute,
		RefreshTokenTTL: time.Duration(getEnvInt("REFRESH_TOKEN_TTL_HOURS", 168)) * time.Hour,
		PermCacheTTL:    time.Duration(getEnvInt("PERM_CACHE_TTL_SEC", 60)) * time.Second,
		DBMaxOpenConns:  getEnvInt("DB_MAX_OPEN_CONNS", 25),
		DBMaxIdleConns:  getEnvInt("DB_MAX_IDLE_CONNS", 10),
	}
}

// loadDotEnv parses key=value pairs from a local .env file without overwriting existing OS env vars.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return // Silently ignore if .env does not exist (e.g., in production containers)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if val, ok := os.LookupEnv(key); ok {
		if parsed, err := strconv.Atoi(val); err == nil {
			return parsed
		}
	}
	return fallback
}
