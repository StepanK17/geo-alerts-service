package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Server   ServerConfig
	Postgres PostgresConfig
	Redis    RedisConfig
	Webhook  WebhookConfig
	Auth     AuthConfig
	Stats    StatsConfig
}

type ServerConfig struct {
	Host            string
	Port            string
	ShutdownTimeout time.Duration
}

type PostgresConfig struct {
	Host            string
	Port            string
	User            string
	Password        string
	Database        string
	SSLMode         string
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
}

func (p PostgresConfig) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		p.User, p.Password, p.Host, p.Port, p.Database, p.SSLMode,
	)
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

func (r RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%s", r.Host, r.Port)
}

type WebhookConfig struct {
	URL           string
	MaxAttempts   int
	RetryInterval time.Duration
	Timeout       time.Duration
}

type AuthConfig struct {
	APIKey string
}

type StatsConfig struct {
	TimeWindowMinutes int
}

func Load() (*Config, error) {
	cfg := &Config{
		Server: ServerConfig{
			Host:            getEnv("SERVER_HOST", "0.0.0.0"),
			Port:            getEnv("SERVER_PORT", "8080"),
			ShutdownTimeout: getDurationEnv("SERVER_SHUTDOWN_TIMEOUT", 10*time.Second),
		},
		Postgres: PostgresConfig{
			Host:            getEnv("POSTGRES_HOST", "localhost"),
			Port:            getEnv("POSTGRES_PORT", "5432"),
			User:            getEnv("POSTGRES_USER", "postgres"),
			Password:        getEnv("POSTGRES_PASSWORD", "postgres"),
			Database:        getEnv("POSTGRES_DB", "geo_alerts"),
			SSLMode:         getEnv("POSTGRES_SSL_MODE", "disable"),
			MaxConns:        int32(getIntEnv("POSTGRES_MAX_CONNS", 10)),
			MinConns:        int32(getIntEnv("POSTGRES_MIN_CONNS", 2)),
			MaxConnLifetime: getDurationEnv("POSTGRES_MAX_CONN_LIFETIME", time.Hour),
			MaxConnIdleTime: getDurationEnv("POSTGRES_MAX_CONN_IDLE_TIME", 30*time.Minute),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnv("REDIS_PORT", "6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getIntEnv("REDIS_DB", 0),
		},
		Webhook: WebhookConfig{
			URL:           getEnv("WEBHOOK_URL", "http://localhost:9090/webhook"),
			MaxAttempts:   getIntEnv("WEBHOOK_MAX_ATTEMPTS", 5),
			RetryInterval: getDurationEnv("WEBHOOK_RETRY_INTERVAL", 5*time.Second),
			Timeout:       getDurationEnv("WEBHOOK_TIMEOUT", 10*time.Second),
		},
		Auth: AuthConfig{
			APIKey: getEnv("API_KEY", ""),
		},
		Stats: StatsConfig{
			TimeWindowMinutes: getIntEnv("STATS_TIME_WINDOW_MINUTES", 60),
		},
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) validate() error {
	if c.Auth.APIKey == "" {
		return fmt.Errorf("API_KEY is required")
	}

	if c.Webhook.URL == "" {
		return fmt.Errorf("WEBHOOK_URL is required")
	}

	if c.Stats.TimeWindowMinutes <= 0 {
		return fmt.Errorf("STATS_TIME_WINDOW_MINUTES must be positive")
	}

	return nil
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getIntEnv(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	if value, exists := os.LookupEnv(key); exists {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
