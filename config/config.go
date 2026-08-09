package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds all application configuration.
type Config struct {
	AppName            string
	AppPort            string
	AppEnv             string
	DBHost             string
	DBPort             string
	DBUser             string
	DBPassword         string
	DBName             string
	UploadPath         string
	MaxUploadSize      int64
	CORSAllowedOrigins string
}

// LoadConfig loads the application configuration from local.env.
func LoadConfig() (*Config, error) {

	appEnv := os.Getenv("APP_ENV")

	if appEnv == "" {
		appEnv = "local"
	}

	environmentFile := fmt.Sprintf(
		"env/%s.env",
		appEnv,
	)

	err := godotenv.Load(environmentFile)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to load %s: %w",
			environmentFile,
			err,
		)
	}

	maxUploadSize, err := strconv.ParseInt(
		os.Getenv("MAX_UPLOAD_SIZE"),
		10,
		64,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"invalid MAX_UPLOAD_SIZE: %w",
			err,
		)
	}

	cfg := &Config{
		AppName: os.Getenv("APP_NAME"),
		AppPort: os.Getenv("APP_PORT"),
		AppEnv:  appEnv,

		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     os.Getenv("DB_PORT"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),

		UploadPath:    os.Getenv("UPLOAD_PATH"),
		MaxUploadSize: maxUploadSize,

		CORSAllowedOrigins: os.Getenv("CORS_ALLOWED_ORIGINS"),
	}

	return cfg, nil
}
