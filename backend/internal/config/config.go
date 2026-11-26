package config

import "os"

type Config struct {
	HTTPAddress string
	DatabaseURL string
	UploadsDir  string
}

func Load() Config {
	return Config{
		HTTPAddress: envOr("HTTP_ADDRESS", ":8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		UploadsDir:  envOr("UPLOADS_DIR", "uploads"),
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
