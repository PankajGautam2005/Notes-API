package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort string

	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	JWTSecret string

	CORSAllowedOrigins []string
}

func Load() (*Config, error) {

	// Load .env file. Environment variables already set by
	// the operating system take precedence.
	_ = godotenv.Load()

	dbPort, err := strconv.Atoi(os.Getenv("DB_PORT"))
	if err != nil {
		return nil, fmt.Errorf("invalid DB_PORT: %w", err)
	}

	cfg := &Config{
		AppPort:    os.Getenv("APP_PORT"),
		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     dbPort,
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
		DBSSLMode:  os.Getenv("DB_SSLMODE"),
		JWTSecret:  os.Getenv("JWT_SECRET"),
	}

	if cfg.AppPort == "" {
		cfg.AppPort = "8080"
	}

	if cfg.DBHost == "" || cfg.DBUser == "" ||
		cfg.DBName == "" || cfg.DBPort <= 0 ||
		cfg.DBPassword == "" || cfg.DBSSLMode == "" {
		return nil, fmt.Errorf("missing required database configuration")
	}

	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}

	origins, err := parseOrigins(os.Getenv("CORS_ALLOWED_ORIGINS"))
	if err != nil {
		return nil, err
	}
	cfg.CORSAllowedOrigins = origins

	return cfg, nil
}

// parseOrigins splits a comma-separated list such as
// "http://localhost:3000,https://app.example.com".
func parseOrigins(value string) ([]string, error) {
	var origins []string

	for _, origin := range strings.Split(value, ",") {
		origin = strings.TrimSuffix(strings.TrimSpace(origin), "/")
		if origin == "" {
			continue
		}

		// An origin is a scheme and host only. "*" is rejected on purpose.
		u, err := url.Parse(origin)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Path != "" ||
			strings.Contains(u.Host, "*") {
			return nil, fmt.Errorf("invalid origin in CORS_ALLOWED_ORIGINS: %q", origin)
		}

		origins = append(origins, origin)
	}

	return origins, nil
}
