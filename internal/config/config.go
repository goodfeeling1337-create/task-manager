package config

import (
	"errors"
	"os"
)

type Config struct {
	AppPort    string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string
	JWTSecret  string
}

func LoadConfig() (Config, error) {
	var cfg Config
	cfg.AppPort = os.Getenv("APP_PORT")
	cfg.DBHost = os.Getenv("DB_HOST")
	cfg.DBPort = os.Getenv("DB_PORT")
	cfg.DBUser = os.Getenv("DB_USER")
	cfg.DBPassword = os.Getenv("DB_PASSWORD")
	cfg.DBName = os.Getenv("DB_NAME")
	cfg.DBSSLMode = os.Getenv("DB_SSLMODE")
	cfg.JWTSecret = os.Getenv("JWT_SECRET")

	if cfg.AppPort == "" {
		return cfg, errors.New("APP_PORT is required")
	}
	if cfg.DBHost == "" {
		return cfg, errors.New("DB_HOST is required")
	}
	if cfg.DBPort == "" {
		return cfg, errors.New("DB_PORT is required")
	}
	if cfg.DBUser == "" {
		return cfg, errors.New("DB_USER is required")
	}
	if cfg.DBPassword == "" {
		return cfg, errors.New("DB_PASSWORD is required")
	}
	if cfg.DBName == "" {
		return cfg, errors.New("DB_NAME is required")
	}
	if cfg.JWTSecret == "" {
		return cfg, errors.New("JWT_SECRET is required")
	}
	return cfg, nil
}
