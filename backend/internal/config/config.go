package config

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	App         AppConfig
	DB          DatabaseConfig
	JWT         JWTConfig
	Upload      UploadConfig
	SMTP        SMTPConfig
	RateLimiter RateLimiterConfig
}

type AppConfig struct {
	Name string
	Env  string
	Port string
	URL  string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	Name     string
	User     string
	Password string
	DSN      string
}

type JWTConfig struct {
	Secret            string
	AccessExpiration  time.Duration
	RefreshExpiration time.Duration
}

type UploadConfig struct {
	MaxSize      int64 // in bytes
	AllowedTypes []string
	TempDir      string
}

type SMTPConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

type RateLimiterConfig struct {
	AuthRateLimit   int // requests per minute
	UploadRateLimit int // requests per minute
	WindowDuration  time.Duration
}

func Load() (*Config, error) {
	// Load .env file from project root
	if err := godotenv.Load("../../.env"); err != nil {
		// Continue without .env file for production
		fmt.Println("Warning: .env file not found, using defaults")
	}

	cfg := &Config{
		App: AppConfig{
			Name: getEnv("APP_NAME", "perizinan"),
			Env:  getEnv("APP_ENV", "development"),
			Port: getEnv("APP_PORT", "8080"),
			URL:  getEnv("APP_URL", "http://localhost:8080"),
		},
		DB: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			Name:     getEnv("DB_NAME", "perizinan_geo"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", ""),
		},
		JWT: JWTConfig{
			Secret:            getEnv("JWT_SECRET", "your-secret-key-change-this"),
			AccessExpiration:  30 * time.Minute,
			RefreshExpiration: 7 * 24 * time.Hour, // 7 days
		},
		Upload: UploadConfig{
			MaxSize:      20 * 1024 * 1024, // 20MB
			AllowedTypes: []string{"application/zip", "application/x-zip-compressed"},
			TempDir:      "/tmp/perizinan-uploads",
		},
		SMTP: SMTPConfig{
			Host:     getEnv("MAIL_HOST", "localhost"),
			Port:     getEnv("MAIL_PORT", "587"),
			Username: getEnv("MAIL_USERNAME", ""),
			Password: getEnv("MAIL_PASSWORD", ""),
			From:     getEnv("SMTP_FROM", "noreply@perizinan.com"),
		},
		RateLimiter: RateLimiterConfig{
			AuthRateLimit:   5, // 5 requests per minute
			UploadRateLimit: 3, // 3 requests per minute
			WindowDuration:  time.Minute,
		},
	}

	// Build DSN for database connection
	cfg.DB.DSN = "host=" + cfg.DB.Host +
		" port=" + cfg.DB.Port +
		" dbname=" + cfg.DB.Name +
		" user=" + cfg.DB.User +
		" password=" + cfg.DB.Password +
		" sslmode=disable"

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
