package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	DatabaseURL   string
	ProcessorURL  string
	InternalToken string
}

func Load() Config {
	_ = godotenv.Load() // .env opsional

	return Config{
		Port:          get("PORT", "8081"),
		DatabaseURL:   get("DATABASE_URL", "postgres://famus:famus@localhost:5432/famus?sslmode=disable"),
		ProcessorURL:  get("PROCESSOR_URL", "http://localhost:8080"),
		InternalToken: get("INTERNAL_TOKEN", "change-me"),
	}
}

func get(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
