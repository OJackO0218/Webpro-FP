// Package config loads application configuration from environment variables.
//
// File: config.go
// Purpose: Load and validate environment configuration (.env + OS env).
// Owner: Nella
// Expected: Validate required production settings (e.g., non-default SESSION_SECRET).
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

const minSessionSecretLen = 32

type Config struct {
	AppPort       string
	AppEnv        string
	SkipDB        bool
	DBHost        string
	DBPort        string
	DBUser        string
	DBPassword    string
	DBName        string
	SessionSecret string
	Judge0BaseURL string
	Judge0Token   string
}

// Load reads .env (if present) and populates Config from environment variables.
func Load() (*Config, error) {
	// Ignore missing .env file so container/CI environments can pass env vars directly.
	_ = godotenv.Load()

	skipDB, err := strconv.ParseBool(getEnv("SKIP_DB", "false"))
	if err != nil {
		return nil, fmt.Errorf("invalid SKIP_DB value: %w", err)
	}

	cfg := &Config{
		AppPort:       getEnv("APP_PORT", "8080"),
		AppEnv:        getEnv("APP_ENV", "development"),
		SkipDB:        skipDB,
		DBHost:        getEnv("DB_HOST", "127.0.0.1"),
		DBPort:        getEnv("DB_PORT", "3306"),
		DBUser:        getEnv("DB_USER", "coderush"),
		DBPassword:    getEnv("DB_PASSWORD", ""),
		DBName:        getEnv("DB_NAME", "coderush"),
		SessionSecret: getEnv("SESSION_SECRET", ""),
		Judge0BaseURL: getEnv("JUDGE0_BASE_URL", "https://ce.judge0.com"),
		Judge0Token:   getEnv("JUDGE0_TOKEN", ""),
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// Validate enforces stricter configuration checks in production environments.
func (c *Config) Validate() error {
	if c.AppEnv != "production" {
		return nil
	}
	if len(c.SessionSecret) < minSessionSecretLen || strings.Contains(strings.ToLower(c.SessionSecret), "change_me") {
		return errors.New("production requires SESSION_SECRET of at least 32 characters without placeholder values")
	}
	if !c.SkipDB && (c.DBPassword == "" || strings.Contains(strings.ToLower(c.DBPassword), "change_me")) {
		return errors.New("production requires a non-placeholder DB_PASSWORD")
	}
	return nil
}

// DSN builds the MySQL data source name for go-sql-driver/mysql.
func (c *Config) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&loc=UTC",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName,
	)
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}
