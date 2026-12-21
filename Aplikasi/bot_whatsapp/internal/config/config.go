package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPAddr     string // internal, untuk core-api
	WSAddr       string // publik, untuk web-dashboard
	DatabaseURL  string // store whatsmeow
	CoreAPIURL   string
	ServerKeyAES string
	GeminiModel  string
}

func Load() Config {
	_ = godotenv.Load() // .env opsional

	return Config{
		HTTPAddr:     get("HTTP_ADDR", "127.0.0.1:8081"),
		WSAddr:       get("WS_ADDR", ":8082"),
		DatabaseURL:  get("DATABASE_URL", "postgres://Murot:Murot@localhost:5432/Murot?sslmode=disable"),
		CoreAPIURL:   get("CORE_API_URL", "http://localhost:8080"),
		ServerKeyAES: os.Getenv("SERVER_KEY_AES256_GCM"),
		GeminiModel:  get("GEMINI_LLM_MODEL", "gemini-3.8-flash"),
	}
}

func get(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
