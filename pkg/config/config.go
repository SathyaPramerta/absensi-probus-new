package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// DatabaseConfig holds connection settings for a PostgreSQL database.
type DatabaseConfig struct {
	Name            string
	Driver          string
	Host            string
	Port            string
	User            string
	Password        string
	DBName          string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime int
	Optional        bool
}

// Config stores application-wide configuration loaded from environment variables.
type Config struct {
	AppName             string
	AppEnv              string
	AppPort             string
	GinMode             string
	APIPrefix           string
	AppTimezone         string
	JWTSecret           string
	JWTExpirationHours  int
	AttendanceSecretKey string
	CORSAllowedOrigins  []string
	RateLimitRPS        float64
	RateLimitBurst      int
	IPFilterEnabled     bool
	AllowedIPs          []string
	StoragePath         string
	StorageURL          string
	ErrorLogPath        string
	ErrorLogMaxSizeMB   int
	SPAEnabled          bool
	Databases           map[string]DatabaseConfig
}

// LoadConfig reads .env (if present) and parses configuration into Config.
func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Println("[Config] .env file not found, using OS environment variables")
	}

	cfg := &Config{
		AppName:             getEnv("APP_NAME", "Absensi-Probus"),
		AppEnv:              getEnv("APP_ENV", "development"),
		AppPort:             getEnv("APP_PORT", "8080"),
		GinMode:             getEnv("GIN_MODE", defaultGinMode()),
		APIPrefix:           getEnv("API_PREFIX", "/api/v1"),
		AppTimezone:         getEnv("APP_TIMEZONE", "Asia/Makassar"),
		JWTSecret:           getEnvAny("dev-absensi-probus-jwt-secret-key-min-32-chars", "JWT_SECRET", "APP_KEY"),
		JWTExpirationHours:  getEnvAsInt("JWT_EXPIRATION_HOURS", 24),
		AttendanceSecretKey: getEnvAny("", "ATTENDANCE_SECRET_KEY", "APP_KEY"),
		CORSAllowedOrigins:  parseCommaSeparated(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173")),
		RateLimitRPS:        getEnvAsFloat("RATE_LIMIT_RPS", 20.0),
		RateLimitBurst:      getEnvAsInt("RATE_LIMIT_BURST", 40),
		IPFilterEnabled:     getEnvAsBool("IP_FILTER_ENABLED", false),
		AllowedIPs:          parseCommaSeparated(getEnv("ALLOWED_IPS", "")),
		StoragePath:         getEnv("STORAGE_PATH", "./storage/uploads"),
		StorageURL:          getEnv("STORAGE_URL", "/storage"),
		ErrorLogPath:        getEnv("ERROR_LOG_PATH", "./storage/logs/error.log"),
		ErrorLogMaxSizeMB:   getEnvAsInt("ERROR_LOG_MAX_SIZE_MB", 5),
		SPAEnabled:          getEnvAsBool("SPA_ENABLED", false),
		Databases:           make(map[string]DatabaseConfig),
	}

	if strings.EqualFold(cfg.AppEnv, "production") &&
		(len(cfg.JWTSecret) < 32 || cfg.JWTSecret == "dev-absensi-probus-jwt-secret-key-min-32-chars") {
		return nil, fmt.Errorf("JWT_SECRET must be explicitly configured with at least 32 characters in production")
	}

	if cfg.AttendanceSecretKey == "" {
		cfg.AttendanceSecretKey = cfg.JWTSecret
	}

	cfg.Databases["default"] = DatabaseConfig{
		Name:            "default",
		Driver:          strings.ToLower(strings.TrimSpace(getEnvAny("postgres", "DB_DRIVER", "DB_CONNECTION"))),
		Host:            getEnv("DB_HOST", "127.0.0.1"),
		Port:            getEnv("DB_PORT", "5432"),
		User:            getEnvAny("postgres", "DB_USER", "DB_USERNAME"),
		Password:        getEnv("DB_PASSWORD", "postgres"),
		DBName:          getEnvAny("absensi_dev", "DB_NAME", "DB_DATABASE"),
		SSLMode:         getEnv("DB_SSLMODE", "disable"),
		MaxOpenConns:    getEnvAsInt("DB_MAX_OPEN_CONNS", 25),
		MaxIdleConns:    getEnvAsInt("DB_MAX_IDLE_CONNS", 10),
		ConnMaxLifetime: getEnvAsInt("DB_CONN_MAX_LIFETIME_MIN", 5),
		Optional:        false,
	}

	return cfg, nil
}

func defaultGinMode() string {
	if strings.EqualFold(os.Getenv("APP_DEBUG"), "false") || strings.EqualFold(os.Getenv("APP_ENV"), "production") {
		return "release"
	}
	return "debug"
}

func getEnvAny(defaultVal string, keys ...string) string {
	for _, key := range keys {
		if val := strings.TrimSpace(os.Getenv(key)); val != "" {
			return val
		}
	}
	return defaultVal
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func getEnvAsInt(key string, defaultVal int) int {
	valStr := os.Getenv(key)
	if valStr == "" {
		return defaultVal
	}
	val, err := strconv.Atoi(valStr)
	if err != nil {
		return defaultVal
	}
	return val
}

func getEnvAsFloat(key string, defaultVal float64) float64 {
	valStr := os.Getenv(key)
	if valStr == "" {
		return defaultVal
	}
	val, err := strconv.ParseFloat(valStr, 64)
	if err != nil {
		return defaultVal
	}
	return val
}

func getEnvAsBool(key string, defaultVal bool) bool {
	valStr := strings.TrimSpace(os.Getenv(key))
	if valStr == "" {
		return defaultVal
	}
	val, err := strconv.ParseBool(valStr)
	if err != nil {
		return defaultVal
	}
	return val
}

func parseCommaSeparated(val string) []string {
	if strings.TrimSpace(val) == "" {
		return []string{}
	}
	parts := strings.Split(val, ",")
	var result []string
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
