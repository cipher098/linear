package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds all application configuration.
type Config struct {
	App   AppConfig
	DB    DBConfig
	Redis RedisConfig
	JWT   JWTConfig
	Email EmailConfig
	Asynq AsynqConfig
	Cipher CipherConfig
}

type AppConfig struct {
	Env     string
	Port    string
	BaseURL string
}

type DBConfig struct {
	DSN string
}

type RedisConfig struct {
	URL      string
	Addr     string
	Password string
	DB       int
}

type JWTConfig struct {
	AccessSecret  string
	RefreshSecret string
	AccessTTL     int // minutes
	RefreshTTL    int // days
}

type EmailConfig struct {
	APIKey string
	From   string
}

type AsynqConfig struct {
	Concurrency int
}

type CipherConfig struct {
	Key string
}

// Load reads .env (if present) then environment variables.
func Load() *Config {
	_ = godotenv.Load()

	return &Config{
		App: AppConfig{
			Env:     getEnv("APP_ENV", "development"),
			Port:    getEnvAny("APP_PORT", "PORT", "8080"),
			BaseURL: getEnv("APP_BASE_URL", "http://localhost:8080"),
		},
		DB: DBConfig{
			DSN: requireEnv("DB_DSN"),
		},
		Redis: RedisConfig{
			URL:      getEnv("REDIS_URL", ""),
			Addr:     getEnv("REDIS_ADDR", "localhost:6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvInt("REDIS_DB", 0),
		},
		JWT: JWTConfig{
			AccessSecret:  requireEnv("JWT_ACCESS_SECRET"),
			RefreshSecret: requireEnv("JWT_REFRESH_SECRET"),
			AccessTTL:     getEnvInt("JWT_ACCESS_TTL_MINUTES", 15),
			RefreshTTL:    getEnvInt("JWT_REFRESH_TTL_DAYS", 30),
		},
		Email: EmailConfig{
			APIKey: getEnv("RESEND_API_KEY", ""),
			From:   getEnv("RESEND_FROM", "Linear <noreply@example.com>"),
		},
		Asynq: AsynqConfig{
			Concurrency: getEnvInt("ASYNQ_CONCURRENCY", 10),
		},
		Cipher: CipherConfig{
			Key: getEnv("CIPHER_KEY", ""),
		},
	}
}

func requireEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic("required environment variable not set: " + key)
	}
	return v
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func getEnvAny(keys ...string) string {
	// last element is the default
	for i, k := range keys {
		if i == len(keys)-1 {
			return k
		}
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return ""
}

func getEnvInt(key string, defaultVal int) int {
	v := os.Getenv(key)
	if v == "" {
		return defaultVal
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return defaultVal
	}
	return n
}
