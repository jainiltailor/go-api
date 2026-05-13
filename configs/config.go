package configs

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config is the single source of truth for all application settings.
// Populated from environment variables (or .env in development).
type Config struct {
	// Server
	Port   string
	AppEnv string

	// Database — SQL Server
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string

	// JWT
	JWTSecret      string
	JWTExpiryHours int

	// Logging
	LogLevel string
}

// Load reads configuration. In development, loads from .env file first.
// In production (Docker/k8s), environment variables are injected directly.
func Load() *Config {
	// Load .env only in non-production — in prod, env vars come from k8s secrets
	if os.Getenv("APP_ENV") != "production" {
		if err := godotenv.Load(); err != nil {
			log.Println("No .env file found — using system environment variables")
		}
	}

	cfg := &Config{
		Port:           getEnv("PORT", "8080"),
		AppEnv:         getEnv("APP_ENV", "development"),
		DBHost:         getEnv("DB_HOST", "localhost"),
		DBPort:         getEnvInt("DB_PORT", 1433),
		DBUser:         getEnv("DB_USER", "sa"),
		DBPassword:     getEnv("DB_PASSWORD", ""),
		DBName:         getEnv("DB_NAME", "ProductsDB"),
		JWTSecret:      getEnv("JWT_SECRET", "change-me-in-production"),
		JWTExpiryHours: getEnvInt("JWT_EXPIRY_HOURS", 24),
		LogLevel:       getEnv("LOG_LEVEL", "info"),
	}

	cfg.validate()
	return cfg
}

// DSN builds the SQL Server connection string (Data Source Name).
// Format used by go-mssqldb driver.
//
// Example output:
//
//	sqlserver://sa:pass@localhost:1433?database=ProductsDB&connection+timeout=30
func (c *Config) DSN() string {
	return fmt.Sprintf(
		"sqlserver://%s:%s@%s:%d?database=%s&connection+timeout=30&encrypt=disable",
		c.DBUser,
		c.DBPassword,
		c.DBHost,
		c.DBPort,
		c.DBName,
	)
}

// validate panics early if required config is missing.
// Better to crash at startup than fail mysteriously at runtime.
func (c *Config) validate() {
	if c.DBPassword == "" {
		log.Fatal("FATAL: DB_PASSWORD is required but not set")
	}
	if c.JWTSecret == "change-me-in-production" && c.AppEnv == "production" {
		log.Fatal("FATAL: JWT_SECRET must be changed in production")
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
